package tunnel_handlers

import (
	"bytes"
	"fmt"
	"io"

	"log"

	"github.com/cryptdefender3232/phantom/implant/phantom/encoders"
	"github.com/cryptdefender3232/phantom/implant/phantom/extension"
	"github.com/cryptdefender3232/phantom/implant/phantom/transports"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	pb "github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"
)

var WasmExtensionCache = map[string]*pb.RegisterWasmExtensionReq{}

func ExecWasmExtensionHandler(envelope *pb.Envelope, connection *transports.Connection) {
	req := &pb.ExecWasmExtensionReq{}
	err := proto.Unmarshal(envelope.Data, req)
	if err != nil {
		log.Printf("error decoding message: %v", err)
		return
	}

	extReq, ok := WasmExtensionCache[req.Name]
	if !ok {
		log.Printf("Wasm extension '%s' not found", req.Name)
		return
	}

	wasmBin, err := encoders.Gzip.Decode(extReq.WasmGz)
	if err != nil {
		log.Printf("error decoding Wasm extension: %v", err)
		return
	}

	log.Printf("Decompressed size %d bytes", len(wasmBin))

	wasmExtRuntime, err := extension.NewWasmExtension(extReq.Name, wasmBin, req.MemFS)
	if err != nil {
		log.Printf("error creating wasm extension: %v", err)
		return
	}

	var data []byte
	if req.Interactive {
		data, _ = runInteractive(req, connection, wasmExtRuntime)
	} else {
		data, _ = runNonInteractive(req, wasmExtRuntime)
	}
	connection.Send <- &pb.Envelope{
		ID:   envelope.ID,
		Type: pb.MsgExecWasmExtension,
		Data: data,
	}
}

func runNonInteractive(req *pb.ExecWasmExtensionReq, wasm *extension.WasmExtension) ([]byte, error) {
	log.Printf("Executing non-interactive wasm extension")

	stdout := &bytes.Buffer{}
	go func() {
		for {
			buf := make([]byte, 1024)
			n, err := wasm.Stdout.Reader.Read(buf)
			stdout.Write(buf[:n])
			if err == io.EOF {
				return
			}
			if err != nil {
				log.Printf("error reading stdout: %v", err)
				return
			}
		}
	}()

	stderr := &bytes.Buffer{}
	go func() {
		for {
			buf := make([]byte, 1024)
			n, err := wasm.Stderr.Reader.Read(buf)
			stderr.Write(buf[:n])
			if err == io.EOF {
				return
			}
			if err != nil {
				log.Printf("error reading stderr: %v", err)
				return
			}
		}
	}()

	exitCode, err := wasm.Execute(req.Args)
	errMsg := ""
	if err != nil {
		log.Printf("error executing wasm extension: %v", err)
		errMsg = err.Error()
	}

	return proto.Marshal(&pb.ExecWasmExtension{
		Stdout:   stdout.Bytes(),
		Stderr:   stderr.Bytes(),
		ExitCode: exitCode,
		Response: &commonpb.Response{Err: errMsg},
	})
}

func runInteractive(req *pb.ExecWasmExtensionReq, conn *transports.Connection, wasm *extension.WasmExtension) ([]byte, error) {
	log.Printf("[wasm] Executing interactive wasm extension on tunnel %d", req.TunnelID)

	log.Printf("[wasm] binding to tunnel ...")
	tunnel := transports.NewTunnel(
		req.TunnelID,
		wasm.Stdin.Writer,
		wasm.Stdout.Reader,
	)
	conn.AddTunnel(tunnel)

	cleanup := func(reason string, err error) {
		log.Printf("[wasm] Closing tunnel request %d (%s). Err: %v", tunnel.ID, reason, err)
		tunnelClose, _ := proto.Marshal(&pb.TunnelData{
			Closed:   true,
			TunnelID: tunnel.ID,
		})
		conn.Send <- &pb.Envelope{
			Type: pb.MsgTunnelClose,
			Data: tunnelClose,
		}
	}

	go func() (uint32, error) {
		log.Printf("[wasm] executing module entrypoint ...")
		exitCode, err := wasm.Execute(req.Args)
		if err != nil || exitCode != 0 {
			log.Printf("[wasm] error executing wasm extension (%d): %v", exitCode, err)
		}
		log.Printf("[wasm] exit code: %d", exitCode)
		log.Printf("[wasm] closing tunnel ...")
		wasm.Stdout.Writer.Write([]byte(fmt.Sprintf("\r\n*** exit code %d ***\r\n", exitCode)))
		wasm.Stdout.Writer.Write([]byte("Wait 10 seconds and press <enter> to continue ...\r\n"))
		wasm.Close()
		tunnel.Close()
		return exitCode, err
	}()

	log.Printf("[wasm] starting tWriters/stream readers ...")
	for _, rc := range tunnel.Readers {
		if rc == nil {
			continue
		}
		go func(stream io.ReadCloser) {
			tWriter := tunnelWriter{
				conn: conn,
				tun:  tunnel,
			}
			log.Printf("[wasm] tWriter: %v stream: %v", tWriter, stream)
			_, err := io.Copy(tWriter, stream)
			if err != nil {
				cleanup("io error", err)
				return
			}
			if err == io.EOF {
				cleanup("EOF", err)
				return
			}
		}(rc)
	}

	return proto.Marshal(&pb.ExecWasmExtension{
		Response: &commonpb.Response{Err: ""},
	})
}

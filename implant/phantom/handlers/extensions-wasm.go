package handlers


import (


	"log"


	"github.com/cryptdefender3232/phantom/implant/phantom/handlers/tunnel_handlers"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	pb "github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"
)


func listWasmExtensionsHandler(data []byte, resp RPCResponse) {
	log.Printf("List Wasm extensions ...")

	names := []string{}
	for name := range tunnel_handlers.WasmExtensionCache {
		names = append(names, name)
	}
	wasmExt, _ := proto.Marshal(&pb.ListWasmExtensions{Names: names, Response: &commonpb.Response{}})
	resp(wasmExt, nil)
}

func registerWasmExtensionHandler(data []byte, resp RPCResponse) {
	wasmExtReq := &pb.RegisterWasmExtensionReq{}
	err := proto.Unmarshal(data, wasmExtReq)
	if err != nil {
		log.Printf("error decoding message: %v", err)
		return
	}

	log.Printf("Registering Wasm extension: %s (%d bytes)", wasmExtReq.Name, len(wasmExtReq.WasmGz))

	tunnel_handlers.WasmExtensionCache[wasmExtReq.Name] = wasmExtReq

	log.Printf("*** Wasm extensions cache ***")
	for name := range tunnel_handlers.WasmExtensionCache {
		log.Printf(" - %s", name)
	}

	wasmExt, _ := proto.Marshal(&pb.RegisterWasmExtension{Response: &commonpb.Response{}})
	resp(wasmExt, nil)
}

func deregisterWasmExtensionHandler(data []byte, resp RPCResponse) {
	wasmExtReq := &pb.DeregisterWasmExtensionReq{}
	err := proto.Unmarshal(data, wasmExtReq)
	if err != nil {
		log.Printf("error decoding message: %v", err)
		return
	}

	errMsg := ""
	if _, ok := tunnel_handlers.WasmExtensionCache[wasmExtReq.Name]; ok {
		delete(tunnel_handlers.WasmExtensionCache, wasmExtReq.Name)
	} else {
		errMsg = "Wasm extension not registered"
	}
	wasmExt, _ := proto.Marshal(&pb.RegisterWasmExtension{
		Response: &commonpb.Response{Err: errMsg},
	})
	resp(wasmExt, nil)
}

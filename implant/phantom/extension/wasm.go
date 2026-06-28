//go:build (windows && (amd64 || 386)) || (darwin && (arm64 || amd64)) || (linux && (amd64 || 386))

package extension


import (
	"context"
	"fmt"
	"io"
	"sync"

	"log"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	wasi "github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
)

type wasmPipe struct {
	Reader *io.PipeReader
	Writer *io.PipeWriter
}

type WasmExtension struct {
	Name string
	ctx  context.Context
	lock sync.Mutex

	mod     wazero.CompiledModule
	config  wazero.ModuleConfig
	runtime wazero.Runtime
	closer  api.Closer

	Stdin  *wasmPipe
	Stdout *wasmPipe
	Stderr *wasmPipe
}

func (w *WasmExtension) IsExecuting() bool {
	return w.lock.TryLock()
}

func (w *WasmExtension) Execute(args []string) (uint32, error) {
	w.lock.Lock()
	defer w.lock.Unlock()

	log.Printf("[wasm ext] '%s' execute with args: %s", w.Name, args)

	args = append([]string{"wasi"}, args...)
	conf := w.config.WithArgs(args...)
	if _, err := w.runtime.InstantiateModule(w.ctx, w.mod, conf); err != nil {
		if exitErr, ok := err.(*sys.ExitError); ok && exitErr.ExitCode() != 0 {
			fmt.Fprintf(w.Stderr.Writer, "exit_code: %d\n", exitErr.ExitCode())
			log.Printf("[wasm ext] '%s' exited with non-zero code: %d", w.Name, exitErr.ExitCode())
			return exitErr.ExitCode(), nil
		} else if !ok {
			log.Printf("[wasm ext] '%s' exited with error: %s", w.Name, err.Error())
			return 0, err
		}
	}
	return 0, nil
}

func (w *WasmExtension) Close() error {
	w.Stdin.Reader.Close()
	w.Stdout.Reader.Close()
	w.Stderr.Reader.Close()
	return w.closer.Close(w.ctx)
}

func NewWasmExtension(name string, wasm []byte, memFS map[string][]byte) (*WasmExtension, error) {
	stdinReader, stdinWriter := io.Pipe()
	stdoutReader, stdoutWriter := io.Pipe()
	stderrReader, stderrWriter := io.Pipe()
	wasmExt := &WasmExtension{
		Name: name,
		ctx:  context.Background(),
		lock: sync.Mutex{},

		Stdin:  &wasmPipe{Reader: stdinReader, Writer: stdinWriter},
		Stdout: &wasmPipe{Reader: stdoutReader, Writer: stdoutWriter},
		Stderr: &wasmPipe{Reader: stderrReader, Writer: stderrWriter},
	}
	wasmExt.runtime = wazero.NewRuntime(wasmExt.ctx)
	wasmExt.config = wazero.NewModuleConfig().
		WithStdin(wasmExt.Stdin.Reader).
		WithStdout(wasmExt.Stdout.Writer).
		WithStderr(wasmExt.Stderr.Writer).
		WithFS(makeWasmMemFS(memFS))

	var err error
	wasmExt.closer, err = wasi.Instantiate(wasmExt.ctx, wasmExt.runtime)
	if err != nil {
		return nil, err
	}
	wasmExt.mod, err = wasmExt.runtime.CompileModule(wasmExt.ctx, wasm)
	if err != nil {
		return nil, err
	}
	return wasmExt, nil
}

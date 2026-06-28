//go:build !((windows && (amd64 || 386)) || (darwin && (arm64 || amd64)) || (linux && (amd64 || 386)))

package extension



import (
	"errors"
	"io"
)

type wasmPipe struct {
	Reader *io.PipeReader
	Writer *io.PipeWriter
}

type WasmExtension struct {
	Name string

	Stdin  *wasmPipe
	Stdout *wasmPipe
	Stderr *wasmPipe
}

func (w *WasmExtension) IsExecuting() bool {
	return false
}

func (w *WasmExtension) Execute(args []string) (uint32, error) {
	return 0, errors.New("Wasm extensions are not yet supported on this platform")
}

func (w *WasmExtension) Close() error {
	return nil
}

func NewWasmExtension(name string, wasm []byte, memFS map[string][]byte) (*WasmExtension, error) {
	return nil, errors.New("Wasm extensions are not supported on this platform")
}

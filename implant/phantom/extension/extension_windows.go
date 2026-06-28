package extension


import (
	"errors"
	"sync"
	"syscall"
	"unsafe"

	"log"

	"github.com/moloch--/memmod"
)

const (
	Success = 0
	Failure = 1
)

type WindowsExtension struct {
	id     string
	data   []byte
	module *memmod.Module
	arch   string
	init   string
	sync.Mutex
}

func NewWindowsExtension(data []byte, id string, arch string, init string) *WindowsExtension {
	return &WindowsExtension{
		id:   id,
		data: data,
		arch: arch,
		init: init,
	}
}

func (w *WindowsExtension) GetID() string {
	return w.id
}

func (w *WindowsExtension) GetArch() string {
	return w.arch
}

func (w *WindowsExtension) Load() error {
	var err error
	if len(w.data) == 0 {
		return errors.New("{{if .Config.Debug}} extension data is empty {{end}}")
	}
	w.Lock()
	defer w.Unlock()
	w.module, err = memmod.LoadLibrary(w.data)
	if err != nil {
		return err
	}
	if w.init != "" {
		initProc, errInit := w.module.ProcAddressByName(w.init)
		if errInit == nil {
			log.Printf("Calling %s\n", w.init)
			syscall.Syscall(initProc, 0, 0, 0, 0)
		} else {
			return errInit
		}
	}
	return nil
}

func (w *WindowsExtension) Call(export string, arguments []byte, onFinish func([]byte)) error {
	var (
		argumentsPtr  uintptr
		argumentsSize uintptr
	)
	if w.module == nil {
		return errors.New("{{if .Config.Debug}} module not loaded {{end}}")
	}
	callback := syscall.NewCallback(newWindowsExtensionCallback(onFinish))
	exportPtr, err := w.module.ProcAddressByName(export)
	if err != nil {
		return err
	}
	if len(arguments) > 0 {
		argumentsPtr = uintptr(unsafe.Pointer(&arguments[0]))
		argumentsSize = uintptr(uint32(len(arguments)))
	}
	log.Printf("Calling %s, arguments addr: 0x%08x, args size: %08x\n", export, argumentsPtr, argumentsSize)
	w.Lock()
	defer w.Unlock()
	_, _, errNo := syscall.Syscall(exportPtr, 3, argumentsPtr, argumentsSize, callback)
	if errNo != 0 {
		return errors.New(errNo.Error())
	}

	return nil
}

func newWindowsExtensionCallback(onFinish func([]byte)) func(data uintptr, dataLen uintptr) uintptr {
	return func(data uintptr, dataLen uintptr) uintptr {
		outDataSize := int(dataLen)
		outBytes := unsafe.Slice((*byte)(unsafe.Pointer(data)), outDataSize)
		if dataLen > 0 {
			onFinish(outBytes)
		}
		return Success
	}
}

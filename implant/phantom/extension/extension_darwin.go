package extension


import (
	"bytes"
	"runtime"
	"sync"
	"unsafe"

	"log"

	"github.com/Binject/universal"
)

type DarwinExtension struct {
	id          string
	data        []byte
	module      *universal.Library
	arch        string
	serverStore bool
	init        string
	sync.Mutex
}

type extensionArguments struct {
	inDataSize  uintptr
	inDataBuff  uintptr
	outDataSize uintptr
	outDataBuff uintptr
}

func NewDarwinExtension(data []byte, id string, arch string, init string) *DarwinExtension {
	return &DarwinExtension{
		id:   id,
		data: data,
		arch: arch,
		init: init,
	}
}

func (d *DarwinExtension) GetID() string {
	return d.id
}

func (d *DarwinExtension) GetArch() string {
	return d.arch
}

func (d *DarwinExtension) Load() error {
	var err error
	d.Lock()
	defer d.Unlock()
	loader, err := universal.NewLoader()
	if err != nil {
		return err
	}
	d.module, err = loader.LoadLibrary(d.id, &d.data)
	if err != nil {
		return err
	}
	if d.init != "" {
		if _, errInit := d.module.Call(d.init); errInit != nil {
			return errInit
		}
	}
	return nil
}

func (d *DarwinExtension) Call(export string, arguments []byte, onFinish func([]byte)) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	extArgs := extensionArguments{}
	if len(arguments) > 0 {
		extArgs.inDataBuff = uintptr(unsafe.Pointer(&arguments[0]))
		extArgs.inDataSize = uintptr(uint64(len(arguments)))
	}
	log.Printf("Calling %s, arg size: %d\n", export, extArgs.inDataSize)
	d.Lock()
	defer d.Unlock()
	_, err := d.module.Call(export, uintptr(unsafe.Pointer(&extArgs)))
	if err != nil {
		return err
	}
	log.Printf("%s done!\n", export)
	outData := new(bytes.Buffer)
	outDataSize := int(extArgs.outDataSize)
	log.Printf("Out data size: %d\n", outDataSize)
	for i := 0; i < outDataSize; i++ {
		b := (*byte)(unsafe.Pointer(uintptr(i) + extArgs.outDataBuff))
		outData.WriteByte(*b)
	}
	if outData.Len() > 0 {
		onFinish(outData.Bytes())
	}
	return nil
}

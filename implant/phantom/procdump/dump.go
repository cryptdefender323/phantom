package procdump


type ProcessDump interface {
	Data() []byte
}

func DumpProcess(pid int32) (ProcessDump, error) {
	return dumpProcess(pid)
}

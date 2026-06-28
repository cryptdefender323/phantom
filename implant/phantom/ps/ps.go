package ps

import "os"


type Process interface {
	Pid() int

	PPid() int

	Executable() string

	Owner() string

	Architecture() string
}

func Processes(fullInfo bool) ([]Process, error) {
	return processes(fullInfo)
}

func FindProcess(pid int, fullInfo bool) (Process, error) {
	return findProcess(pid, fullInfo)
}

func Kill(pid int) error {
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}

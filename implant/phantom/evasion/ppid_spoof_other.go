//go:build !windows

package evasion

func SpawnWithSpoofedParent(targetExe string, parentName string) (*SpoofedProcess, error) {
	return nil, nil
}

type SpoofedProcess struct {
	PID    uint32
	Handle uintptr
}

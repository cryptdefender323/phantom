//go:build !windows

package evasion

func InitIndirectSyscalls() error { return nil }

func GetSyscallNumber(name string) (uint16, bool) { return 0xFFFF, false }

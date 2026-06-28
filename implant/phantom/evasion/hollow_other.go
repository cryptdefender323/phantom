//go:build !windows

package evasion

func InjectShellcode(shellcode []byte, hostProcess string, parentName string) error {
	return nil
}

//go:build !windows

package evasion

func PatchAMSI() error { return nil }

func PatchETW() error { return nil }

func PatchAll() {}

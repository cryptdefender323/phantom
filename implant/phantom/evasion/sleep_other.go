//go:build !windows

package evasion

import "time"

func EnableSleepObfuscation() {}

func ObfuscatedSleep(ms uint32) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
}

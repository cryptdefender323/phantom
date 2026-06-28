//go:build !windows && !linux

package screen

func Screenshot() []byte {
	return []byte{}
}

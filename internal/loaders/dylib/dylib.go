package dylib

import (
	"github.com/cryptdefender3232/beignet"
)

type Options struct {
	EntrySymbol string
	Compress    bool
}

func ToShellcode(dylibData []byte, opts Options) ([]byte, error) {
	return beignet.DylibToShellcode(dylibData, beignet.Options{
		EntrySymbol: opts.EntrySymbol,
		Compress:    opts.Compress,
	})
}

func FileToShellcode(path string, opts Options) ([]byte, error) {
	return beignet.DylibFileToShellcode(path, beignet.Options{
		EntrySymbol: opts.EntrySymbol,
		Compress:    opts.Compress,
	})
}

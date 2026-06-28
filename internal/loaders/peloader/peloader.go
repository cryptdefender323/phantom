package peloader

import (
	"context"

	wasmdonut "github.com/cryptdefender3232/wasm-donut"
)

const (
	ArchX86 = 1
	ArchX64 = 2
	ArchX84 = 3
)

const (
	EntropyNone    = 1
	EntropyRandom  = 2
	EntropyDefault = 3
)

const (
	CompressNone  = 1
	CompressAPLib = 2
)

const (
	ExitThread  = 1
	ExitProcess = 2
	ExitBlock   = 3
)

const (
	BypassNone     = 1
	BypassAbort    = 2
	BypassContinue = 3
)

const (
	HeadersOverwrite = 1
	HeadersKeep      = 2
)

type GenerateOptions struct {
	Ext      string
	Args     string
	Class    string
	Method   string
	Domain   string
	Runtime  string
	Arch     int
	Bypass   int
	Headers  int
	Entropy  int
	Compress int
	ExitOpt  int
	Thread   bool
	Unicode  bool
	OEP      uint32
}

type GenerateResult struct {
	Loader []byte
}

func Generate(ctx context.Context, input []byte, ext string, opts GenerateOptions) (GenerateResult, error) {
	upstream := wasmdonut.GenerateOptions{
		Ext:      opts.Ext,
		Args:     opts.Args,
		Class:    opts.Class,
		Method:   opts.Method,
		Domain:   opts.Domain,
		Runtime:  opts.Runtime,
		Arch:     opts.Arch,
		Bypass:   opts.Bypass,
		Headers:  opts.Headers,
		Entropy:  opts.Entropy,
		Compress: opts.Compress,
		ExitOpt:  opts.ExitOpt,
		Thread:   opts.Thread,
		Unicode:  opts.Unicode,
		OEP:      opts.OEP,
	}
	res, err := wasmdonut.Generate(ctx, input, ext, upstream)
	if err != nil {
		return GenerateResult{}, err
	}
	return GenerateResult{Loader: res.Loader}, nil
}

// +build ignore

package pty

import "C"

const (
	_C_SPECNAMELEN = C.SPECNAMELEN
)

type fiodgnameArg C.struct_fiodname_args

// +build ignore

package pty

import "C"

type ptmget C.struct_ptmget

var ioctl_PTMGET = C.PTMGET

// +build ignore


// +godefs map struct_in_addr [4]byte
// +godefs map struct_in6_addr [16]byte
// +godefs map struct_ [16]byte

package netstat

import "C"


const (
	sizeofPtr      = C.sizeofPtr
	sizeofShort    = C.sizeof_short
	sizeofInt      = C.sizeof_int
	sizeofLong     = C.sizeof_long
	sizeofLongLong = C.sizeof_longlong
)


type (
	_C_short     C.short
	_C_int       C.int
	_C_long      C.long
	_C_long_long C.longlong
)

type In6Addr C.struct_in6_addr

type InAddr4in6 C.struct_in_addr_4in6

type XSockbuf C.struct_xsockbuf

type XSocket64 C.struct_xsocket64

type Xinpgen C.struct_xinpgen

type InPCB64ListEntry C.struct_inpcb64_list_entry

type Xinpcb64 C.struct_xinpcb64

type XTCPcb64 C.struct_xtcpcb64

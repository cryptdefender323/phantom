package generate


import (
	"encoding/binary"
	"math"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func ShellcodeRDIToFile(dllPath string, functionName string) (shellcodePath string, err error) {
	shellcode, err := ShellcodeRDI(dllPath, functionName, "")
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(dllPath)
	filename := strings.Replace(path.Base(dllPath), ".dll", ".bin", 1)
	filePath := filepath.Join(dir, filename)
	os.WriteFile(filePath, shellcode, 0700)
	return filePath, nil
}

func ShellcodeRDI(dllPath string, functionName string, userdata string) (shellcode []byte, err error) {
	userDataStr := userdata
	clearHeader := true

	dllBytes, err := os.ReadFile(dllPath)
	if err != nil {
		return []byte{}, err
	}

	var hashFunction []byte
	if functionName != "" {
		hashFunctionUint32 := hashFunctionName(functionName)
		hashFunction = pack(hashFunctionUint32)
	} else {
		hashFunction = pack(uint32(0x10))
	}

	flags := 0
	if clearHeader {
		flags |= 0x1
	}
	var userData []byte
	if userDataStr != "" {
		userData = []byte(userDataStr)
	}
	shellcode = convertToShellcode(dllBytes, hashFunction, userData, flags)
	return shellcode, nil

}

func ShellcodeRDIFromBytes(data []byte, functionName string, arguments string) (shellcode []byte, err error) {

	clearHeader := true
	userDataStr := arguments

	var hashFunction []byte
	if functionName != "" {
		hashFunctionUint32 := hashFunctionName(functionName)
		hashFunction = pack(hashFunctionUint32)
	} else {
		hashFunction = pack(uint32(0x10))
	}

	flags := 0
	if clearHeader {
		flags |= 0x1
	}
	var userData []byte
	if userDataStr != "" {
		userData = []byte(userDataStr)
	}
	shellcode = convertToShellcode(data, hashFunction, userData, flags)
	return shellcode, nil
}

func convertToShellcode(dllBytes, functionHash, userData []byte, flags int) []byte {

	if userData == nil {
		userData = []byte("None")
	}

	var final []byte

	if is64BitDLL(dllBytes) {

		bootstrapSize := 64

		bootstrap := []byte{0xe8, 0x00, 0x00, 0x00, 0x00}

		dllOffset := bootstrapSize - len(bootstrap) + len(rdiShellcode64)

		bootstrap = append(bootstrap, 0x59)

		bootstrap = append(bootstrap, 0x49, 0x89, 0xc8)

		bootstrap = append(bootstrap, 0x48, 0x81, 0xc1)

		bootstrap = append(bootstrap, pack(uint32(dllOffset))...)

		bootstrap = append(bootstrap, 0xba)
		bootstrap = append(bootstrap, functionHash...)

		bootstrap = append(bootstrap, 0x49, 0x81, 0xc0)
		userDataLocation := dllOffset + len(dllBytes)
		bootstrap = append(bootstrap, pack(uint32(userDataLocation))...)

		bootstrap = append(bootstrap, 0x41, 0xb9)
		bootstrap = append(bootstrap, pack(uint32(len(userData)))...)

		bootstrap = append(bootstrap, 0x56)

		bootstrap = append(bootstrap, 0x48, 0x89, 0xe6)

		bootstrap = append(bootstrap, 0x48, 0x83, 0xe4, 0xf0)

		bootstrap = append(bootstrap, 0x48, 0x83, 0xec)
		bootstrap = append(bootstrap, 0x30)

		bootstrap = append(bootstrap, 0xC7, 0x44, 0x24)
		bootstrap = append(bootstrap, 0x20)
		bootstrap = append(bootstrap, pack(uint32(flags))...)

		bootstrap = append(bootstrap, 0xe8)
		bootstrap = append(bootstrap, byte(bootstrapSize-len(bootstrap)-4))
		bootstrap = append(bootstrap, 0x00, 0x00, 0x00)

		bootstrap = append(bootstrap, 0x48, 0x89, 0xf4)

		bootstrap = append(bootstrap, 0x5e)

		bootstrap = append(bootstrap, 0xc3)

		final = append(bootstrap, rdiShellcode64...)
		final = append(final, dllBytes...)
		final = append(final, userData...)

	} else {

		bootstrapSize := 45

		bootstrap := []byte{0xe8, 0x00, 0x00, 0x00, 0x00}

		dllOffset := bootstrapSize - len(bootstrap) + len(rdiShellcode32)

		bootstrap = append(bootstrap, 0x58)

		bootstrap = append(bootstrap, 0x89, 0xc3)

		bootstrap = append(bootstrap, 0x05)
		bootstrap = append(bootstrap, pack(uint32(dllOffset))...)

		bootstrap = append(bootstrap, 0x81, 0xc3)
		userDataLocation := dllOffset + len(dllBytes)
		bootstrap = append(bootstrap, pack(uint32(userDataLocation))...)

		bootstrap = append(bootstrap, 0x68)
		bootstrap = append(bootstrap, pack(uint32(flags))...)

		bootstrap = append(bootstrap, 0x68)
		bootstrap = append(bootstrap, pack(uint32(len(userData)))...)

		bootstrap = append(bootstrap, 0x53)

		bootstrap = append(bootstrap, 0x68)
		bootstrap = append(bootstrap, functionHash...)

		bootstrap = append(bootstrap, 0x50)

		bootstrap = append(bootstrap, 0xe8)
		bootstrap = append(bootstrap, byte(bootstrapSize-len(bootstrap)-4))
		bootstrap = append(bootstrap, 0x00, 0x00, 0x00)

		bootstrap = append(bootstrap, 0x83, 0xc4, 0x14)

		bootstrap = append(bootstrap, 0xc3)

		final = append(bootstrap, rdiShellcode32...)
		final = append(final, dllBytes...)
		final = append(final, userData...)
	}

	return final

}

func pack(val uint32) []byte {
	bytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(bytes, val)
	return bytes
}

func hashFunctionName(name string) uint32 {
	function := []byte(name)
	function = append(function, 0x00)

	functionHash := uint32(0)

	for _, b := range function {
		functionHash = ror(functionHash, 13, 32)
		functionHash += uint32(b)
	}

	return functionHash
}

func ror(val uint32, rBits uint32, maxBits uint32) uint32 {
	exp := uint32(math.Exp2(float64(maxBits))) - 1
	return ((val & exp) >> (rBits % maxBits)) | (val << (maxBits - (rBits % maxBits)) & exp)
}

func is64BitDLL(dllBytes []byte) bool {
	machineIA64 := uint16(512)
	machineAMD64 := uint16(34404)

	headerOffset := binary.LittleEndian.Uint32(dllBytes[60:64])
	machine := binary.LittleEndian.Uint16(dllBytes[headerOffset+4 : headerOffset+4+2])

	if machine == machineIA64 || machine == machineAMD64 {
		return true
	}
	return false
}

package arm64


import (
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/moloch--/go-keystone"
)

const (
	xorKeySize   = 8
	xorBlockSize = 8
)

func Xor(data []byte, key []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("xor encoder: empty payload")
	}
	if len(key) != xorKeySize {
		return nil, fmt.Errorf("xor encoder: invalid key length %d", len(key))
	}

	blockCount := (len(data) + xorBlockSize - 1) / xorBlockSize
	if blockCount <= 0 {
		return nil, fmt.Errorf("xor encoder: invalid block count %d", blockCount)
	}

	paddedLen := blockCount * xorBlockSize
	encoded := make([]byte, paddedLen)
	copy(encoded, data)

	for i := 0; i < paddedLen; i += xorBlockSize {
		for j := 0; j < xorKeySize; j++ {
			encoded[i+j] ^= key[j]
		}
	}

	stub, err := buildDecoderStub(blockCount, key)
	if err != nil {
		return nil, err
	}
	return append(stub, encoded...), nil
}

func buildDecoderStub(blockCount int, key []byte) ([]byte, error) {
	if blockCount <= 0 {
		return nil, fmt.Errorf("xor encoder: invalid block count %d", blockCount)
	}
	if len(key) != xorKeySize {
		return nil, fmt.Errorf("xor encoder: invalid key length %d", len(key))
	}

	engine, err := keystone.NewEngine(keystone.ARCH_ARM64, keystone.MODE_LITTLE_ENDIAN)
	if err != nil {
		return nil, err
	}
	defer func() { _ = engine.Close() }()

	keyValue := binary.LittleEndian.Uint64(key)

	var sb strings.Builder
	sb.Grow(512)

	sb.WriteString("adr x19, payload\n")
	emitMovImm64(&sb, "x20", uint64(blockCount))
	emitMovImm64(&sb, "x21", keyValue)

	sb.WriteString("mov x22, x20\n")
	sb.WriteString("lsl x22, x22, #3\n")

	sb.WriteString("mov x0, #0\n")
	sb.WriteString("mov x1, x22\n")
	sb.WriteString("mov x2, #3\n")
	sb.WriteString("mov x3, #0x1002\n")
	sb.WriteString("mov x4, #-1\n")
	sb.WriteString("mov x5, #0\n")
	sb.WriteString("mov x8, #222\n")
	emitMovImm64(&sb, "x16", 0x020000C5)
	sb.WriteString("svc #0\n")
	sb.WriteString("tbnz x0, #63, mmap_linux\n")
	sb.WriteString("b mmap_ok\n")
	sb.WriteString("mmap_linux:\n")
	sb.WriteString("mov x0, #0\n")
	sb.WriteString("mov x1, x22\n")
	sb.WriteString("mov x2, #3\n")
	sb.WriteString("mov x3, #0x22\n")
	sb.WriteString("mov x4, #-1\n")
	sb.WriteString("mov x5, #0\n")
	sb.WriteString("mov x8, #222\n")
	emitMovImm64(&sb, "x16", 0x020000C5)
	sb.WriteString("svc #0\n")
	sb.WriteString("mmap_ok:\n")
	sb.WriteString("mov x23, x0\n")

	sb.WriteString("mov x0, x23\n")
	sb.WriteString("mov x1, x20\n")
	sb.WriteString("mov x2, x19\n")
	sb.WriteString("decode:\n")
	sb.WriteString("ldr x3, [x2], #8\n")
	sb.WriteString("eor x3, x3, x21\n")
	sb.WriteString("str x3, [x0], #8\n")
	sb.WriteString("subs x1, x1, #1\n")
	sb.WriteString("b.ne decode\n")

	sb.WriteString("mov x0, x23\n")
	sb.WriteString("mov x1, x22\n")
	sb.WriteString("mov x2, #5\n")
	sb.WriteString("mov x8, #226\n")
	emitMovImm64(&sb, "x16", 0x0200004A)
	sb.WriteString("svc #0\n")

	sb.WriteString("br x23\n")
	sb.WriteString("payload:\n")

	inst, err := engine.Assemble(sb.String(), 0)
	if err != nil {
		return nil, err
	}
	if len(inst) == 0 || len(inst)%4 != 0 {
		return nil, fmt.Errorf("xor encoder: unexpected decoder stub length %d", len(inst))
	}
	return inst, nil
}

func emitMovImm64(sb *strings.Builder, reg string, imm uint64) {
	lo := uint16(imm & 0xffff)
	m16 := uint16((imm >> 16) & 0xffff)
	m32 := uint16((imm >> 32) & 0xffff)
	m48 := uint16((imm >> 48) & 0xffff)

	fmt.Fprintf(sb, "movz %s, #0x%X\n", reg, lo)
	fmt.Fprintf(sb, "movk %s, #0x%X, lsl #16\n", reg, m16)
	fmt.Fprintf(sb, "movk %s, #0x%X, lsl #32\n", reg, m32)
	fmt.Fprintf(sb, "movk %s, #0x%X, lsl #48\n", reg, m48)
}

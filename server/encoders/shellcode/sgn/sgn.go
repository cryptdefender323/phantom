package sgn


import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/cryptdefender3232/phantom/server/log"
	sgnpkg "github.com/moloch--/sgn/pkg"
)

var (
	sgnLog = log.NamedLogger("shellcode", "sgn")

	ErrFailedToEncode = errors.New("failed to encode shellcode")
)

type SGNConfig struct {
	Architecture   string
	Asci           bool
	BadChars       []byte
	Iterations     int
	MaxObfuscation int
	PlainDecoder   bool
	Safe           bool

	Verbose bool

	Output string
	Input  string
}

func EncodeShellcode(shellcode []byte, arch string, iterations int, badChars []byte) ([]byte, error) {
	cfg := SGNConfig{
		Architecture:   arch,
		Iterations:     iterations,
		BadChars:       badChars,
		PlainDecoder:   false,
		Safe:           true,
		MaxObfuscation: 100,
	}
	return EncodeShellcodeWithConfig(shellcode, cfg)
}

func EncodeShellcodeWithConfig(shellcode []byte, cfg SGNConfig) ([]byte, error) {
	sgnLog.Infof("[sgn] EncodeShellcode: %d bytes", len(shellcode))

	if len(shellcode) == 0 {
		return nil, fmt.Errorf("%w: empty payload", ErrFailedToEncode)
	}

	arch, err := parseArchitecture(cfg.Architecture)
	if err != nil {
		sgnLog.Errorf("[sgn] EncodeShellcode invalid architecture %q: %s", cfg.Architecture, err)
		return nil, fmt.Errorf("%w: %s", ErrFailedToEncode, err)
	}

	if cfg.Iterations < 0 {
		cfg.Iterations = 0
	}

	needsConstraints := cfg.Asci || len(cfg.BadChars) > 0
	seed := sgnpkg.GetRandomByte()
	const maxAttempts = 64

	var lastErr error
	for attempt := range maxAttempts {
		encoder, err := newEncoderWithConfig(arch, cfg)
		if err != nil {
			sgnLog.Errorf("[sgn] EncodeShellcode setup failed: %s", err)
			return nil, fmt.Errorf("%w: %s", ErrFailedToEncode, err)
		}
		encoder.Seed = seed

		data, err := encoder.Encode(shellcode)
		if err != nil {
			fallbackEncoder, fallbackErr := newEncoderWithConfig(arch, cfg)
			if fallbackErr != nil {
				lastErr = fmt.Errorf("primary: %w, fallback setup: %w", err, fallbackErr)
				sgnLog.Warnf("[sgn] EncodeShellcode attempt %d failed (fallback setup): %s / %s", attempt+1, err, fallbackErr)
				seed = nextSeed(seed)
				continue
			}
			fallbackEncoder.Seed = seed
			data, fallbackErr = simpleEncode(fallbackEncoder, shellcode)
			if fallbackErr != nil {
				lastErr = fmt.Errorf("primary: %w, fallback encode: %w", err, fallbackErr)
				sgnLog.Warnf("[sgn] EncodeShellcode attempt %d failed (fallback encode): %s / %s", attempt+1, err, fallbackErr)
				seed = nextSeed(seed)
				continue
			}
		}

		if len(data) == 0 {
			lastErr = fmt.Errorf("attempt %d returned empty payload", attempt+1)
			sgnLog.Warnf("[sgn] EncodeShellcode attempt %d returned empty payload", attempt+1)
			seed = nextSeed(seed)
			continue
		}

		if !needsConstraints || meetsConstraints(data, cfg) {
			return data, nil
		}
		seed = nextSeed(seed)
	}

	if lastErr != nil {
		return nil, fmt.Errorf("%w: %s", ErrFailedToEncode, lastErr)
	}
	return nil, fmt.Errorf("%w: unable to satisfy encoding constraints", ErrFailedToEncode)
}

func newEncoderWithConfig(arch int, cfg SGNConfig) (*sgnpkg.Encoder, error) {
	encoder, err := sgnpkg.NewEncoder(arch)
	if err != nil {
		return nil, err
	}

	if cfg.MaxObfuscation > 0 {
		encoder.ObfuscationLimit = cfg.MaxObfuscation
	}

	encoder.PlainDecoder = cfg.PlainDecoder
	encoder.SaveRegisters = cfg.Safe

	if cfg.Iterations > 0 {
		encoder.EncodingCount = cfg.Iterations
	}

	return encoder, nil
}

func meetsConstraints(data []byte, cfg SGNConfig) bool {
	if cfg.Asci && !isASCIIPrintable(data) {
		return false
	}
	if len(cfg.BadChars) == 0 {
		return true
	}
	for _, bad := range cfg.BadChars {
		if bytes.IndexByte(data, bad) != -1 {
			return false
		}
	}
	return true
}

func isASCIIPrintable(data []byte) bool {
	for _, b := range data {
		if b < 0x20 || b > 0x7e {
			return false
		}
	}
	return true
}

func nextSeed(seed byte) byte {
	return byte((int(seed) + 1) % 255)
}

func parseArchitecture(arch string) (int, error) {
	if arch == "" {
		return 64, nil
	}

	normalized := strings.ToLower(strings.TrimSpace(arch))
	switch normalized {
	case "amd64", "x86_64", "x64", "win64", "64":
		return 64, nil
	case "386", "x86", "i386", "ia32", "win32", "32":
		return 32, nil
	}

	if value, err := strconv.Atoi(normalized); err == nil {
		switch value {
		case 32, 386:
			return 32, nil
		case 64:
			return 64, nil
		}
	}

	return 0, fmt.Errorf("unsupported architecture %q", arch)
}

func simpleEncode(encoder *sgnpkg.Encoder, payload []byte) ([]byte, error) {
	current := append([]byte{}, payload...)
	if encoder.SaveRegisters {
		current = append(current, sgnpkg.SafeRegisterSuffix[encoder.GetArchitecture()]...)
	}

	ciphered := sgnpkg.CipherADFL(current, encoder.Seed)
	encoded, err := encoder.AddADFLDecoder(ciphered)
	if err != nil {
		return nil, err
	}

	if encoder.EncodingCount > 1 {
		encoder.EncodingCount--
		encoder.Seed = sgnpkg.GetRandomByte()
		return simpleEncode(encoder, encoded)
	}

	if encoder.SaveRegisters {
		encoded = append(sgnpkg.SafeRegisterPrefix[encoder.GetArchitecture()], encoded...)
	}

	return encoded, nil
}

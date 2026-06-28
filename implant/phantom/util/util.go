package util

import (
	"crypto/rand"
	"encoding/binary"
	"io"
	"math"
)


func Intn(n int) int {
	if n <= 0 {
		panic("secure.Intn: non-positive n")
	}
	un := uint64(n)

	limit := (math.MaxUint64 / un) * un

	for {
		x := mustRandUint64()
		if x < limit {
			return int(x % un)
		}
	}
}

func Shuffle(n int, swap func(i, j int)) {
	if n < 0 {
		panic("secure.Shuffle: negative n")
	}
	for i := n - 1; i > 0; i-- {
		j := Intn(i + 1)
		if i != j {
			swap(i, j)
		}
	}
}

func mustRandUint64() uint64 {
	var b [8]byte
	if _, err := io.ReadFull(rand.Reader, b[:]); err != nil {
		panic("secure: crypto/rand failure: " + err.Error())
	}
	return binary.LittleEndian.Uint64(b[:])
}

func Int63n(n int64) int64 {
	if n <= 0 {
		panic("secure.Int63n: non-positive n")
	}
	un := uint64(n)

	const max63 = uint64(1<<63 - 1)
	limit := max63 - (max63+1)%un

	for {
		x := randUint63()
		if x <= limit {
			return int64(x % un)
		}
	}
}

func randUint63() uint64 {
	var b [8]byte
	if _, err := io.ReadFull(rand.Reader, b[:]); err != nil {
		panic("secure: crypto/rand failure: " + err.Error())
	}
	return binary.LittleEndian.Uint64(b[:]) & (1<<63 - 1)
}

func Float64() float64 {
	u := randUint53()
	const inv1p53 = 1.0 / (1 << 53)
	return float64(u) * inv1p53
}

func randUint53() uint64 {
	var b [8]byte
	if _, err := io.ReadFull(rand.Reader, b[:]); err != nil {
		panic("secure: crypto/rand failure: " + err.Error())
	}
	return binary.LittleEndian.Uint64(b[:]) >> 11
}

package amd64

import (
	"bytes"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestXorDynamicEncoderMatchesMSFVenom(t *testing.T) {
	if _, err := exec.LookPath("msfvenom"); err != nil {
		t.Skipf("msfvenom not available: %v", err)
	}
	if !keystoneAvailable() {
		t.Skip("keystone assembler not available")
	}

	fixtures, err := fs.Glob(xorFixtures, "testdata

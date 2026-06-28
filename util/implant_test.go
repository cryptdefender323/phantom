package util


import (
	"testing"
)

func TestAllowedName(t *testing.T) {
	notAllowed := [3]string{".", "..", "..test"}
	isAllowed := [6]string{"test", "testing_string", "testing.string", "testing-string", "testing..string", "test.."}

	for i := 0; i < len(notAllowed); i++ {
		if err := AllowedName(notAllowed[i]); err == nil {
			t.Fatalf("failed to deny non allowed implant name")
		}
	}
	for i := 0; i < len(isAllowed); i++ {
		if err := AllowedName(isAllowed[i]); err != nil {
			t.Fatalf("failed to allow allowed implant name")
		}
	}

}

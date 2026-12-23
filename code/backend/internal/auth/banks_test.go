package auth

import (
	"os"
	"regexp"
	"testing"
)

// The selector and the preview QR draw from the frontend's own table, and the
// server's QR from this one: they must be the same ten banks.
func TestBanksMatchTheFrontendTable(t *testing.T) {
	src, err := os.ReadFile("../../../frontend/src/lib/vietqr.ts")
	if err != nil {
		t.Skip("frontend source is not beside the backend")
	}
	found := regexp.MustCompile(`code: "(\w+)", name: "([^"]+)", bin: "(\d+)"`).FindAllStringSubmatch(string(src), -1)
	if len(found) != len(banks) {
		t.Fatalf("frontend lists %d banks, backend %d", len(found), len(banks))
	}
	for i, f := range found {
		if banks[i] != (Bank{Code: f[1], Name: f[2], BIN: f[3]}) {
			t.Errorf("bank %d differs: frontend %v, backend %v", i, f[1:], banks[i])
		}
	}
}

func TestBankByCode(t *testing.T) {
	if b, ok := BankByCode("VCB"); !ok || b.BIN != "970436" {
		t.Fatalf("VCB: %v %v", b, ok)
	}
	if _, ok := BankByCode("nope"); ok {
		t.Fatal("an unknown code was found")
	}
}

package keyvault

import (
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

func TestVaultRoundTrip(t *testing.T) {
	vault, err := New(strings.Repeat("11", 32))
	if err != nil {
		t.Fatal(err)
	}
	address, ciphertext, err := vault.Generate()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(ciphertext, "11") {
		t.Fatal("ciphertext unexpectedly contains master key material")
	}
	key, err := vault.Decrypt(ciphertext)
	if err != nil {
		t.Fatal(err)
	}
	if got := crypto.PubkeyToAddress(key.PublicKey); got != address {
		t.Fatalf("decrypted address = %s, want %s", got, address)
	}
}

func TestVaultRejectsWrongKey(t *testing.T) {
	first, _ := New(strings.Repeat("11", 32))
	second, _ := New(strings.Repeat("22", 32))
	_, ciphertext, _ := first.Generate()
	if _, err := second.Decrypt(ciphertext); err == nil {
		t.Fatal("Decrypt() succeeded with a different master key")
	}
}

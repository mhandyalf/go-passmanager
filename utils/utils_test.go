package utils

import (
	"strings"
	"testing"
)

func TestAESRejectsMissingOrInvalidKey(t *testing.T) {
	for _, key := range []string{"", "short", strings.Repeat("x", 31), strings.Repeat("x", 33)} {
		t.Setenv("AES_KEY", key)
		if _, err := EncryptAES("secret"); err == nil {
			t.Errorf("EncryptAES with key length %d succeeded", len(key))
		}
		if _, err := DecryptAES("not-a-ciphertext"); err == nil {
			t.Errorf("DecryptAES with key length %d succeeded", len(key))
		}
	}
}

func TestAESRoundTrip(t *testing.T) {
	t.Setenv("AES_KEY", strings.Repeat("k", 32))
	ciphertext, err := EncryptAES("vault-secret")
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := DecryptAES(ciphertext)
	if err != nil {
		t.Fatal(err)
	}
	if plaintext != "vault-secret" {
		t.Fatalf("plaintext = %q", plaintext)
	}
}

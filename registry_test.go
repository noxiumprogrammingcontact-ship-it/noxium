package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifyRegistrySignature(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	indexPath := filepath.Join(t.TempDir(), "index.json")
	index := []byte(`{"packages":{"telemetry":"2.0.0"}}`)
	if err := os.WriteFile(indexPath, index, 0600); err != nil {
		t.Fatal(err)
	}
	signature := base64.StdEncoding.EncodeToString(ed25519.Sign(privateKey, index))
	key := base64.StdEncoding.EncodeToString(publicKey)
	if err := verifyRegistrySignature(indexPath, signature, key); err != nil {
		t.Fatal(err)
	}
	if err := verifyRegistrySignature(indexPath, signature+"bad", key); err == nil {
		t.Fatal("tampered signature was accepted")
	}
}

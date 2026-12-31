package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"os"
	"strings"
	"testing"
)

// The next run builds on the list of the last one only if a key of store.pub signed it, and
// a list in which nothing changed keeps its signature.
func TestAListIsHeldToItsSignature(t *testing.T) {
	t.Chdir(t.TempDir())
	write := func(file string, raw []byte) {
		t.Helper()
		if err := os.WriteFile(file, raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	list := func() []byte { raw, _ := os.ReadFile("index.json"); return raw }
	pub, key, _ := ed25519.GenerateKey(nil)
	other, _, _ := ed25519.GenerateKey(nil)
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	t.Setenv("PLUGIN_STORE_KEY", string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})))
	line := func(k []byte) string { return base64.StdEncoding.EncodeToString(k) + "\n" }

	if err := run(); err != nil { // the first list of a store without a key
		t.Fatal(err)
	}
	unsigned := list()
	write("store.pub", []byte(line(other)))
	if err := sign(); err == nil || !bytes.Equal(list(), unsigned) {
		t.Fatalf("signed with a key that store.pub does not have: %v", err)
	}
	write("store.pub", []byte(line(other)+line(pub)))
	if err := run(); err == nil {
		t.Fatal("went on from a list without a signature")
	}
	if err := sign(); err != nil {
		t.Fatal(err)
	}
	signature := list()
	if err := run(); err != nil || !bytes.Equal(list(), signature) {
		t.Fatalf("nothing changed: %v\n%s", err, list())
	}
	for from, to := range map[string]string{"[]": "[ ]", `"signature": "`: `"signature": "AAAA`} {
		write("index.json", bytes.Replace(signature, []byte(from), []byte(to), 1))
		if err := run(); err == nil || !strings.Contains(err.Error(), "store.pub") && !strings.Contains(err.Error(), "signature") {
			t.Errorf("%s: went on from a changed list: %v", from, err)
		}
	}
}

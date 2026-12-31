package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
)

// signed is what the signature of a list is made over: this line and the value of
// "plugins", byte for byte as it stands in index.json. agenticc checks the same.
const signed = "agenticc plugin index 1\n"

// document is index.json. The signature is not there in a list that is not signed yet, or
// of a store without a key: agenticc reads that too and says that it is unverified.
type document struct {
	Signature []byte          `json:"signature,omitempty"`
	Plugins   json.RawMessage `json:"plugins"`
}

func (d document) text() []byte {
	var out bytes.Buffer
	out.WriteString("{\n")
	if d.Signature != nil {
		fmt.Fprintf(&out, "  \"signature\": %q,\n", base64.StdEncoding.EncodeToString(d.Signature))
	}
	fmt.Fprintf(&out, "  \"plugins\": %s\n}\n", d.Plugins)
	return out.Bytes()
}

// verify holds the list of the last run to the keys in store.pub, one a line. The earlier
// versions are only in that list, so a changed one would be signed again as it is.
func (d document) verify() error {
	keys, err := os.ReadFile("store.pub")
	if errors.Is(err, fs.ErrNotExist) {
		return nil // a store that does not sign
	}
	if err != nil {
		return err
	}
	good := func(line string) bool {
		key, err := base64.StdEncoding.DecodeString(line)
		return err == nil && len(key) == ed25519.PublicKeySize && ed25519.Verify(key, append([]byte(signed), d.Plugins...), d.Signature)
	}
	if !slices.ContainsFunc(strings.Fields(string(keys)), good) {
		return errors.New("the list is not signed with a key of store.pub: something other than the publish job wrote it. Bring back the last signed one")
	}
	return nil
}

// sign signs index.json with the key in PLUGIN_STORE_KEY, a PKCS #8 PEM block.
func sign() error {
	var d document
	if err := read("index.json", &d); err != nil {
		return err
	}
	block, _ := pem.Decode([]byte(os.Getenv("PLUGIN_STORE_KEY")))
	if block == nil {
		return errors.New("PLUGIN_STORE_KEY holds no private key")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	key, ok := parsed.(ed25519.PrivateKey)
	if err != nil || !ok {
		return errors.New("PLUGIN_STORE_KEY is not an Ed25519 key in PKCS #8")
	}
	d.Signature = ed25519.Sign(key, append([]byte(signed), d.Plugins...))
	if err := d.verify(); err != nil {
		return fmt.Errorf("PLUGIN_STORE_KEY is not the key of store.pub: %w", err)
	}
	return os.WriteFile("index.json", d.text(), 0o644)
}

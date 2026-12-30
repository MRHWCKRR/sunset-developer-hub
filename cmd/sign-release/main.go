package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sunset.dev/developer-hub/internal/update"
)

func main() {
	if len(os.Args) != 3 {
		panic("usage: sign-release version dist-directory")
	}
	seed, e := base64.StdEncoding.DecodeString(os.Getenv("SUNSET_UPDATE_SIGNING_KEY"))
	if e != nil || len(seed) != ed25519.SeedSize {
		panic("missing or invalid signing key")
	}
	key := ed25519.NewKeyFromSeed(seed)
	if base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)) != update.PublicKey {
		panic("release signing key mismatch")
	}
	v := os.Args[1]
	if v != update.Version {
		panic("updater version must match release tag")
	}
	m := update.Manifest{Version: v, Assets: map[string]update.Asset{}}
	for _, p := range []string{"darwin-arm64", "darwin-amd64", "windows-386", "windows-amd64", "linux-amd64"} {
		name := update.Name(v, p)
		b, e := os.ReadFile(filepath.Join(os.Args[2], name))
		if e != nil {
			panic(e)
		}
		if len(b) == 0 || len(b) > update.Limit {
			panic("invalid asset size")
		}
		h := sha256.Sum256(b)
		m.Assets[p] = update.Asset{Name: name, SHA256: hex.EncodeToString(h[:]), Size: int64(len(b))}
	}
	b, e := json.Marshal(m)
	if e != nil {
		panic(e)
	}
	fmt.Printf("\n%s%s:%s -->\n", update.Marker, base64.StdEncoding.EncodeToString(b), base64.StdEncoding.EncodeToString(ed25519.Sign(key, b)))
}

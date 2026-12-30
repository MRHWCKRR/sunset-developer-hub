package update

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func signed(t *testing.T, m Manifest) (string, string) {
	t.Helper()
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(m)
	return Marker + base64.StdEncoding.EncodeToString(b) + ":" + base64.StdEncoding.EncodeToString(ed25519.Sign(priv, b)) + " -->", base64.StdEncoding.EncodeToString(pub)
}
func TestVersion(t *testing.T) {
	for _, x := range []struct {
		a, b string
		want bool
	}{{"0.1.10", "0.1.2", true}, {"0.1.2", "0.1.2", false}, {"1.0.0", "0.99.99", true}, {"0.1.1", "0.1.2", false}, {"0.1.3-beta", "0.1.2", false}, {"01.0.0", "0.1.2", false}} {
		if Newer(x.a, x.b) != x.want {
			t.Fatal(x)
		}
	}
}
func TestManifest(t *testing.T) {
	a := Asset{Name: Name("0.2.0", "darwin-arm64"), SHA256: strings.Repeat("0", 64), Size: 100}
	m := Manifest{Version: "0.2.0", Assets: map[string]Asset{"darwin-arm64": a}}
	body, key := signed(t, m)
	if _, e := Parse(body, "v0.2.0", key); e != nil {
		t.Fatal(e)
	}
	if _, e := Parse(body, "v0.3.0", key); e == nil {
		t.Fatal("mismatched version accepted")
	}
	if _, e := Parse(body, "v0.2.0", base64.StdEncoding.EncodeToString(make([]byte, 32))); e == nil {
		t.Fatal("wrong key accepted")
	}
	a.Name = "../arbitrary"
	m.Assets["darwin-arm64"] = a
	body, key = signed(t, m)
	if _, e := Parse(body, "v0.2.0", key); e == nil {
		t.Fatal("unsafe name accepted")
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestDownloadIntegrity(t *testing.T) {
	data := "verified release"
	h := sha256.Sum256([]byte(data))
	a := Asset{Name: Name("0.2.0", "darwin-arm64"), SHA256: hex.EncodeToString(h[:]), Size: int64(len(data))}
	m := &Manager{cache: t.TempDir(), client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if !strings.HasPrefix(r.URL.String(), "https://github.com/"+Repository+"/releases/download/v0.2.0/") {
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
	})}}
	if e := m.download(a, "0.2.0"); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(m.cache, a.Name)
	if e := verifyFile(path, a); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte("tampered"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := verifyFile(path, a); e == nil {
		t.Fatal("tampered file accepted")
	}
	a.SHA256 = strings.Repeat("0", 64)
	if e := m.download(a, "0.2.0"); e == nil {
		t.Fatal("bad download accepted")
	}
}
func TestPreferences(t *testing.T) {
	m := &Manager{prefs: filepath.Join(t.TempDir(), "updates.json")}
	if e := m.SetAuto(true); e != nil {
		t.Fatal(e)
	}
	if !m.Status().Auto {
		t.Fatal("auto not set")
	}
	b, e := os.ReadFile(m.prefs)
	if e != nil || !strings.Contains(string(b), "true") {
		t.Fatal("not persisted")
	}
	if e = m.SetAuto(false); e != nil || m.Status().Auto {
		t.Fatal("cannot turn off")
	}
}

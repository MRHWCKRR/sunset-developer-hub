// Package update manages the signed, platform-specific stable release channel.
package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const Version = "0.1.2"
const Repository = "MRHWCKRR/sunset-developer-hub"
const Limit = 128 << 20
const Marker = "<!-- sunset-update-v1:"

type Asset struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}
type Manifest struct {
	Version string           `json:"version"`
	Assets  map[string]Asset `json:"assets"`
}
type Status struct {
	Current  string `json:"current"`
	Latest   string `json:"latest"`
	Phase    string `json:"phase"`
	Error    string `json:"error,omitempty"`
	Auto     bool   `json:"auto"`
	Progress int    `json:"progress"`
	Checked  string `json:"checked,omitempty"`
}
type Manager struct {
	mu           sync.Mutex
	status       Status
	asset        Asset
	cache, prefs string
	client       *http.Client
}

func target() string { return runtime.GOOS + "-" + runtime.GOARCH }
func Name(version, platform string) string {
	suffix := map[string]string{"darwin-arm64": "macOS-arm64.dmg", "darwin-amd64": "macOS-x64.dmg", "windows-386": "windows-x86.zip", "windows-amd64": "windows-x64.zip", "linux-amd64": "linux-x64.tar.gz"}[platform]
	if suffix == "" {
		return ""
	}
	return "Sunset-Developer-Hub-" + version + "-" + suffix
}
func version(v string) ([3]int, error) {
	var p [3]int
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return p, errors.New("invalid version")
	}
	for i, s := range parts {
		n, e := strconv.Atoi(s)
		if e != nil || n < 0 || strconv.Itoa(n) != s {
			return p, errors.New("invalid version")
		}
		p[i] = n
	}
	return p, nil
}
func Newer(a, b string) bool {
	x, e := version(a)
	y, f := version(b)
	if e != nil || f != nil {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}
func Parse(body, tag, key string) (Manifest, error) {
	var m Manifest
	_, rest, ok := strings.Cut(body, Marker)
	if !ok {
		return m, errors.New("release has no signed update manifest")
	}
	envelope, _, ok := strings.Cut(rest, " -->")
	if !ok {
		return m, errors.New("invalid update manifest")
	}
	data, sig, ok := strings.Cut(envelope, ":")
	if !ok {
		return m, errors.New("invalid update signature")
	}
	payload, e := base64.StdEncoding.DecodeString(data)
	if e != nil {
		return m, e
	}
	signature, e := base64.StdEncoding.DecodeString(sig)
	if e != nil {
		return m, e
	}
	pub, e := base64.StdEncoding.DecodeString(key)
	if e != nil || len(pub) != ed25519.PublicKeySize || !ed25519.Verify(ed25519.PublicKey(pub), payload, signature) {
		return m, errors.New("update signature verification failed")
	}
	if e = json.Unmarshal(payload, &m); e != nil {
		return m, e
	}
	if _, e = version(m.Version); e != nil || tag != "v"+m.Version {
		return m, errors.New("update version mismatch")
	}
	for k, a := range m.Assets {
		h, e := hex.DecodeString(a.SHA256)
		if e != nil || len(h) != 32 || a.Size <= 0 || a.Size > Limit || Name(m.Version, k) == "" || a.Name != Name(m.Version, k) {
			return m, errors.New("invalid signed asset metadata")
		}
	}
	return m, nil
}
func New() *Manager {
	m := &Manager{status: Status{Current: Version, Phase: "idle"}, client: &http.Client{Timeout: 3 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Scheme != "https" || len(via) > 8 {
			return errors.New("unsafe update redirect")
		}
		return nil
	}}}
	if c, e := os.UserConfigDir(); e == nil {
		m.prefs = filepath.Join(c, "SunsetDeveloperHub", "updates.json")
		if b, e := os.ReadFile(m.prefs); e == nil {
			var p struct{ Auto bool }
			if json.Unmarshal(b, &p) == nil {
				m.status.Auto = p.Auto
			}
		}
	}
	if c, e := os.UserCacheDir(); e == nil {
		m.cache = filepath.Join(c, "SunsetDeveloperHub", "updates")
		// A previously downloaded, signed release remains installable offline.
		if b, e := os.ReadFile(filepath.Join(m.cache, "release.json")); e == nil && len(b) <= 1<<20 {
			var cached struct{ Tag, Body string }
			if json.Unmarshal(b, &cached) == nil {
				if manifest, e := Parse(cached.Body, cached.Tag, PublicKey); e == nil && Newer(manifest.Version, Version) {
					if a, ok := manifest.Assets[target()]; ok && verifyFile(filepath.Join(m.cache, a.Name), a) == nil {
						m.asset = a
						m.status.Latest = manifest.Version
						m.status.Phase = "ready"
						m.status.Progress = 100
					}
				}
			}
		}
	}
	return m
}
func (m *Manager) Start() {
	go func() {
		m.Check()
		ticker := time.NewTicker(30 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			m.Check()
		}
	}()
}
func (m *Manager) Status() Status { m.mu.Lock(); defer m.mu.Unlock(); return m.status }
func (m *Manager) busy() bool {
	return m.status.Phase == "checking" || m.status.Phase == "downloading" || m.status.Phase == "installing"
}
func (m *Manager) fail(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.status.Phase = "error"
	if m.status.Progress == 100 && m.asset.Name != "" && verifyFile(filepath.Join(m.cache, m.asset.Name), m.asset) == nil {
		m.status.Phase = "ready"
	}
	m.status.Error = err.Error()
}
func (m *Manager) SetAuto(auto bool) error {
	m.mu.Lock()
	if m.prefs == "" {
		m.mu.Unlock()
		return errors.New("preferences directory unavailable")
	}
	if e := os.MkdirAll(filepath.Dir(m.prefs), 0700); e != nil {
		m.mu.Unlock()
		return e
	}
	b, _ := json.Marshal(struct{ Auto bool }{auto})
	f, e := os.CreateTemp(filepath.Dir(m.prefs), "updates-*.tmp")
	if e == nil {
		_, e = f.Write(b)
		ce := f.Close()
		if e == nil {
			e = ce
		}
		if e == nil {
			e = os.Rename(f.Name(), m.prefs)
		}
		os.Remove(f.Name())
	}
	if e != nil {
		m.mu.Unlock()
		return e
	}
	m.status.Auto = auto
	start := auto && m.status.Phase == "available"
	m.mu.Unlock()
	if start {
		m.Download()
	}
	return nil
}
func (m *Manager) Check() {
	m.mu.Lock()
	if m.busy() {
		m.mu.Unlock()
		return
	}
	m.status.Phase = "checking"
	m.status.Error = ""
	m.mu.Unlock()
	go m.check()
}
func (m *Manager) check() {
	req, _ := http.NewRequest("GET", "https://api.github.com/repos/"+Repository+"/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Sunset-Developer-Hub/"+Version)
	r, e := m.client.Do(req)
	if e != nil {
		m.fail(e)
		return
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		m.fail(fmt.Errorf("release service returned HTTP %d", r.StatusCode))
		return
	}
	var rel struct {
		Tag        string `json:"tag_name"`
		Body       string `json:"body"`
		Draft      bool
		Prerelease bool
	}
	if e = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&rel); e != nil {
		m.fail(e)
		return
	}
	v := strings.TrimPrefix(rel.Tag, "v")
	if _, e = version(v); e != nil || rel.Draft || rel.Prerelease {
		m.fail(errors.New("invalid stable release"))
		return
	}
	if !Newer(v, Version) {
		m.mu.Lock()
		m.asset = Asset{}
		m.status.Progress = 0
		m.status.Latest = v
		m.status.Phase = "current"
		m.status.Checked = time.Now().Format(time.RFC3339)
		m.mu.Unlock()
		return
	}
	manifest, e := Parse(rel.Body, rel.Tag, PublicKey)
	if e != nil {
		m.fail(e)
		return
	}
	a, ok := manifest.Assets[target()]
	if !ok {
		m.fail(errors.New("release does not support this platform"))
		return
	}
	m.mu.Lock()
	m.asset = a
	if m.cache != "" && os.MkdirAll(m.cache, 0700) == nil {
		if data, e := json.Marshal(struct{ Tag, Body string }{rel.Tag, rel.Body}); e == nil {
			_ = os.WriteFile(filepath.Join(m.cache, "release.json"), data, 0600)
		}
	}
	m.status.Latest = v
	m.status.Checked = time.Now().Format(time.RFC3339)
	m.status.Phase = "available"
	m.status.Progress = 0
	if m.cache != "" && verifyFile(filepath.Join(m.cache, a.Name), a) == nil {
		m.status.Phase = "ready"
		m.status.Progress = 100
	}
	auto := m.status.Auto && m.status.Phase == "available"
	m.mu.Unlock()
	if auto {
		m.Download()
	}
}
func verifyFile(path string, a Asset) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, a.Size+1))
	if e != nil {
		return e
	}
	if n != a.Size || hex.EncodeToString(h.Sum(nil)) != a.SHA256 {
		return errors.New("download checksum or size mismatch")
	}
	return nil
}

type progressWriter struct {
	m       *Manager
	size, n int64
}

func (p *progressWriter) Write(b []byte) (int, error) {
	p.n += int64(len(b))
	p.m.mu.Lock()
	p.m.status.Progress = min(100, int(p.n*100/p.size))
	p.m.mu.Unlock()
	return len(b), nil
}
func (m *Manager) Download() {
	m.mu.Lock()
	if m.busy() || m.asset.Name == "" || m.status.Phase == "ready" || !Newer(m.status.Latest, Version) {
		m.mu.Unlock()
		return
	}
	a, v := m.asset, m.status.Latest
	m.status.Phase = "downloading"
	m.status.Progress = 0
	m.status.Error = ""
	m.mu.Unlock()
	go func() {
		if e := m.download(a, v); e != nil {
			m.fail(e)
			return
		}
		m.mu.Lock()
		m.status.Phase = "ready"
		m.status.Progress = 100
		m.mu.Unlock()
	}()
}
func (m *Manager) download(a Asset, v string) error {
	if m.cache == "" {
		return errors.New("update cache unavailable")
	}
	if e := os.MkdirAll(m.cache, 0700); e != nil {
		return e
	}
	path := filepath.Join(m.cache, a.Name)
	if verifyFile(path, a) == nil {
		return nil
	}
	r, e := m.client.Get("https://github.com/" + Repository + "/releases/download/v" + v + "/" + a.Name)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("download returned HTTP %d", r.StatusCode)
	}
	f, e := os.CreateTemp(m.cache, "download-*.part")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = io.Copy(io.MultiWriter(f, &progressWriter{m: m, size: a.Size}), io.LimitReader(r.Body, a.Size+1))
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if e = verifyFile(f.Name(), a); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func (m *Manager) Install() error {
	m.mu.Lock()
	if m.status.Phase != "ready" {
		m.mu.Unlock()
		return errors.New("no verified update ready")
	}
	a := m.asset
	m.status.Phase = "installing"
	m.mu.Unlock()
	if e := m.install(a); e != nil {
		m.fail(e)
		return e
	}
	return nil
}

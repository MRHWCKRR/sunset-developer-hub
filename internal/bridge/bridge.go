package bridge

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sunset.dev/developer-hub/internal/update"
	"sync"
	"time"
)

type Port struct {
	Name string `json:"name"`
	USB  bool   `json:"usb"`
	VID  string `json:"vid"`
	PID  string `json:"pid"`
}
type chunk struct {
	seq  uint64
	data string
}
type Bridge struct {
	Update   *update.Manager
	updating bool
	mu       sync.Mutex
	port     serial.Port
	name     string
	chunks   []chunk
	seq      uint64
	failure  string
	flash    bool
}

func listPorts() ([]Port, error) {
	xs, e := enumerator.GetDetailedPortsList()
	if e != nil {
		return nil, e
	}
	out := make([]Port, 0, len(xs))
	for _, p := range xs {
		out = append(out, Port{p.Name, p.IsUSB, p.VID, p.PID})
	}
	return out, nil
}
func knownPort(name string) bool {
	xs, e := listPorts()
	if e != nil {
		return false
	}
	for _, p := range xs {
		if p.Name == name {
			return true
		}
	}
	return false
}
func (b *Bridge) connect(name string, baud int) error {
	if !knownPort(name) {
		return errors.New("select a currently detected serial port")
	}
	switch baud {
	case 9600, 57600, 115200, 230400, 921600:
	default:
		return errors.New("unsupported baud rate")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.port != nil || b.flash || b.updating {
		return errors.New("device is busy")
	}
	p, e := serial.Open(name, &serial.Mode{BaudRate: baud, DataBits: 8, Parity: serial.NoParity, StopBits: serial.OneStopBit})
	if e != nil {
		return e
	}
	if e = p.SetReadTimeout(300 * time.Millisecond); e != nil {
		p.Close()
		return e
	}
	b.port = p
	b.name = name
	b.seq = 0
	b.chunks = nil
	b.failure = ""
	go b.read(p)
	return nil
}
func (b *Bridge) read(p serial.Port) {
	buf := make([]byte, 4096)
	for {
		n, e := p.Read(buf)
		b.mu.Lock()
		if b.port != p {
			b.mu.Unlock()
			return
		}
		if n > 0 {
			b.seq++
			b.chunks = append(b.chunks, chunk{b.seq, string(buf[:n])})
			if len(b.chunks) > 128 {
				b.chunks = b.chunks[len(b.chunks)-128:]
			}
		}
		if e != nil {
			b.failure = e.Error()
			b.port = nil
			b.name = ""
			b.mu.Unlock()
			p.Close()
			return
		}
		b.mu.Unlock()
	}
}
func (b *Bridge) Close() {
	b.mu.Lock()
	p := b.port
	b.port = nil
	b.name = ""
	b.mu.Unlock()
	if p != nil {
		p.Close()
	}
}
func (b *Bridge) send(data string) error {
	if len(data) > 4096 {
		return errors.New("message exceeds 4096 bytes")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.port == nil {
		return errors.New("not connected")
	}
	n, e := b.port.Write([]byte(data))
	if e == nil && n != len(data) {
		e = io.ErrShortWrite
	}
	return e
}
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, e error) { respond(w, 400, map[string]string{"error": e.Error()}) }
func decode(r *http.Request, v any) error {
	return json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(v)
}
func (b *Bridge) Handler(token, host string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != host || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+host) || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Sunset-Token")), []byte(token)) != 1 {
			respond(w, 403, map[string]string{"error": "unauthorized local request"})
			return
		}
		route := strings.TrimPrefix(r.URL.Path, "/api/")
		get := route == "updates/status" || route == "ports" || route == "poll" || route == "workspace" && r.Method == "GET"
		if (get && r.Method != "GET") || (!get && r.Method != "POST") {
			respond(w, 405, map[string]string{"error": "method not allowed"})
			return
		}
		switch route {
		case "updates/status", "updates/check", "updates/download", "updates/preferences", "updates/install":
			if b.Update == nil {
				fail(w, errors.New("updater unavailable"))
				return
			}
			switch route {
			case "updates/check":
				b.Update.Check()
			case "updates/download":
				b.Update.Download()
			case "updates/preferences":
				var v struct{ Auto bool }
				if e := decode(r, &v); e != nil {
					fail(w, e)
					return
				}
				if e := b.Update.SetAuto(v.Auto); e != nil {
					fail(w, e)
					return
				}
			case "updates/install":
				b.mu.Lock()
				if b.flash || b.port != nil || b.updating {
					b.mu.Unlock()
					fail(w, errors.New("disconnect physical hardware and finish programming before restarting"))
					return
				}
				b.updating = true
				b.mu.Unlock()
				if e := b.Update.Install(); e != nil {
					b.mu.Lock()
					b.updating = false
					b.mu.Unlock()
					fail(w, e)
					return
				}
				respond(w, 200, b.Update.Status())
				if f, ok := w.(http.Flusher); ok {
					f.Flush()
				}
				go func() { time.Sleep(500 * time.Millisecond); os.Exit(0) }()
				return
			}
			respond(w, 200, b.Update.Status())

		case "workspace":
			path, e := os.UserConfigDir()
			if e != nil {
				fail(w, e)
				return
			}
			path = filepath.Join(path, "SunsetDeveloperHub", "extensions.json")
			b.mu.Lock()
			defer b.mu.Unlock()
			if r.Method == "GET" {
				data, e := os.ReadFile(path)
				if os.IsNotExist(e) {
					respond(w, 200, map[string]any{"extensions": []any{}})
					return
				}
				if e != nil || len(data) > 131072 {
					fail(w, errors.New("workspace unavailable"))
					return
				}
				var items []json.RawMessage
				if e = json.Unmarshal(data, &items); e != nil {
					fail(w, e)
					return
				}
				respond(w, 200, map[string]any{"extensions": items})
				return
			}
			var v struct{ Extensions []json.RawMessage }
			if e = json.NewDecoder(io.LimitReader(r.Body, 131073)).Decode(&v); e != nil || len(v.Extensions) > 100 {
				fail(w, errors.New("invalid workspace"))
				return
			}
			data, e := json.Marshal(v.Extensions)
			if e != nil || len(data) > 131072 {
				fail(w, errors.New("workspace too large"))
				return
			}
			if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
				fail(w, e)
				return
			}
			f, e := os.CreateTemp(filepath.Dir(path), "extensions-*.tmp")
			if e != nil {
				fail(w, e)
				return
			}
			tmp := f.Name()
			defer os.Remove(tmp)
			_, e = f.Write(data)
			ce := f.Close()
			if e != nil || ce != nil {
				fail(w, errors.New("workspace write failed"))
				return
			}
			if e = os.Rename(tmp, path); e != nil {
				fail(w, e)
				return
			}
			respond(w, 200, map[string]bool{"ok": true})

		case "ports":
			p, e := listPorts()
			if e != nil {
				fail(w, e)
				return
			}
			respond(w, 200, map[string]any{"ports": p})
		case "connect":
			var v struct {
				Port string
				Baud int
			}
			if e := decode(r, &v); e != nil {
				fail(w, e)
				return
			}
			if e := b.connect(v.Port, v.Baud); e != nil {
				fail(w, e)
				return
			}
			respond(w, 200, map[string]string{"port": v.Port})
		case "disconnect":
			b.Close()
			respond(w, 200, map[string]bool{"ok": true})
		case "send":
			var v struct{ Data string }
			if e := decode(r, &v); e != nil {
				fail(w, e)
				return
			}
			if e := b.send(v.Data); e != nil {
				fail(w, e)
				return
			}
			respond(w, 200, map[string]bool{"ok": true})
		case "poll":
			after, _ := strconv.ParseUint(r.URL.Query().Get("after"), 10, 64)
			b.mu.Lock()
			var buf strings.Builder
			if len(b.chunks) > 0 && after+1 < b.chunks[0].seq {
				buf.WriteString("\n[serial buffer overrun: older data dropped]\n")
			}
			for _, c := range b.chunks {
				if c.seq > after {
					buf.WriteString(c.data)
				}
			}
			res := map[string]any{"connected": b.port != nil, "seq": b.seq, "data": buf.String(), "error": b.failure}
			b.mu.Unlock()
			respond(w, 200, res)
		case "flash":
			result, e := b.program(r)
			if e != nil {
				fail(w, e)
				return
			}
			respond(w, 200, map[string]string{"output": result})
		default:
			respond(w, 404, map[string]string{"error": "unknown endpoint"})
		}
	})
}
func validateFlash(offset, confirm string, size int64) (uint64, error) {
	if confirm != "FLASH ESP32" {
		return 0, errors.New("explicit ESP32 confirmation required")
	}
	if !strings.HasPrefix(strings.ToLower(offset), "0x") {
		return 0, errors.New("offset must be hexadecimal")
	}
	addr, e := strconv.ParseUint(offset[2:], 16, 32)
	if e != nil || addr%4096 != 0 || size < 8 || size > 4*1024*1024 || addr+uint64(size) > 4*1024*1024 {
		return 0, errors.New("image must fit 4 MiB CYD ESP32 flash at a 4 KiB aligned offset")
	}
	return addr, nil
}

type cappedBuffer struct{ data []byte }

func (c *cappedBuffer) Write(p []byte) (int, error) {
	c.data = append(c.data, p...)
	if len(c.data) > 65536 {
		c.data = c.data[len(c.data)-65536:]
	}
	return len(p), nil
}
func (b *Bridge) program(r *http.Request) (string, error) {
	q := r.URL.Query()
	port := q.Get("port")
	if !knownPort(port) {
		return "", errors.New("physical port not detected")
	}
	addr, e := validateFlash(q.Get("offset"), q.Get("confirm"), r.ContentLength)
	if e != nil {
		return "", e
	}
	b.mu.Lock()
	if b.port != nil || b.flash || b.updating {
		b.mu.Unlock()
		return "", errors.New("disconnect serial monitor and wait for other programming to finish")
	}
	b.flash = true
	b.mu.Unlock()
	defer func() { b.mu.Lock(); b.flash = false; b.mu.Unlock() }()
	exe, e := exec.LookPath("esptool")
	if e != nil {
		return "", errors.New("esptool v5+ was not found in PATH; install it separately and restart Hub")
	}
	dir, e := os.MkdirTemp("", "sunset-flash-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "image.bin")
	f, e := os.Create(file)
	if e != nil {
		return "", e
	}
	n, e := io.Copy(f, io.LimitReader(r.Body, 4*1024*1024+1))
	closeErr := f.Close()
	if e != nil || closeErr != nil || n != r.ContentLength {
		return "", errors.New("incomplete image upload")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Minute)
	defer cancel()
	run := func(args ...string) (string, error) {
		c := exec.CommandContext(ctx, exe, args...)
		var buf cappedBuffer
		c.Stdout = &buf
		c.Stderr = &buf
		e := c.Run()
		return string(buf.data), e
	}
	base := []string{"--chip", "esp32", "--port", port, "--baud", "115200"}
	pre, e := run(append(append([]string{}, base...), "chip-id")...)
	if e != nil {
		return "", fmt.Errorf("ESP32 identification failed; no write attempted: %s", pre)
	}
	out, e := run(append(append([]string{}, base...), "write-flash", fmt.Sprintf("0x%x", addr), file)...)
	if e != nil {
		return "", fmt.Errorf("esptool failed; check recovery before rebooting: %s", out)
	}
	return pre + "\n" + out, nil
}

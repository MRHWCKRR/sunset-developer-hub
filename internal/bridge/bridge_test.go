package bridge

import (
	"net/http/httptest"
	"testing"
)

func TestGuard(t *testing.T) {
	b := &Bridge{}
	h := b.Handler("secret", "127.0.0.1:123")
	for _, x := range []struct {
		host, token, origin string
		want                int
	}{{"127.0.0.1:123", "", "", 403}, {"evil.test", "secret", "", 403}, {"127.0.0.1:123", "secret", "https://evil.test", 403}, {"127.0.0.1:123", "secret", "", 404}} {
		r := httptest.NewRequest("POST", "http://"+x.host+"/api/unknown", nil)
		r.Header.Set("X-Sunset-Token", x.token)
		r.Header.Set("Origin", x.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != x.want {
			t.Fatalf("got %d want %d", w.Code, x.want)
		}
	}
}
func TestFlashValidation(t *testing.T) {
	for _, x := range []struct {
		off, confirm string
		n            int64
		ok           bool
	}{{"0x1000", "FLASH ESP32", 1024, true}, {"0x1001", "FLASH ESP32", 1024, false}, {"0x400000", "FLASH ESP32", 1024, false}, {"0x1000", "wrong", 1024, false}, {"0x1000", "FLASH ESP32", 0, false}} {
		_, e := validateFlash(x.off, x.confirm, x.n)
		if (e == nil) != x.ok {
			t.Fatalf("%+v error=%v", x, e)
		}
	}
}

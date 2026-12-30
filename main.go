package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"sunset.dev/developer-hub/internal/bridge"
	"sunset.dev/developer-hub/internal/update"
	"time"
)

//go:embed ui/*
var content embed.FS

func main() {
	if len(os.Args) == 4 && os.Args[1] == "--sunset-apply-update" {
		if e := update.Apply(os.Args[2], os.Args[3]); e != nil {
			log.Print(e)
			os.Exit(1)
		}
		return
	}
	browser := flag.Bool("browser", false, "serve the desktop workspace in the local default browser")
	flag.Parse()
	go func() { time.Sleep(5 * time.Second); update.Cleanup() }()
	up := update.New()
	up.Start()
	b := &bridge.Bridge{Update: up}
	defer b.Close()
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		log.Fatal(e)
	}
	host := l.Addr().String()
	var key [32]byte
	if _, e = rand.Read(key[:]); e != nil {
		log.Fatal(e)
	}
	token := hex.EncodeToString(key[:])
	static, _ := fs.Sub(content, "ui")
	mux := http.NewServeMux()
	mux.Handle("/api/", b.Handler(token, host))
	mux.Handle("/", http.FileServer(http.FS(static)))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second}
	defer server.Close()
	go func() {
		if e := server.Serve(l); e != nil && e != http.ErrServerClosed {
			log.Print(e)
		}
	}()
	url := "http://" + host + "/#token=" + token
	if *browser || os.Getenv("SUNSET_BROWSER") == "1" {
		fmt.Println(url)
		browserRun(url)
		return
	}
	desktopRun(url)
}

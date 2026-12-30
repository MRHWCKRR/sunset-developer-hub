//go:build !windows

package main

import (
	"os"
	"os/exec"
	"os/signal"
	"runtime"
)

func browserRun(url string) {
	if os.Getenv("SUNSET_NO_OPEN") != "1" {
		tool := "xdg-open"
		if runtime.GOOS == "darwin" {
			tool = "open"
		}
		exec.Command(tool, url).Start()
	}
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
}

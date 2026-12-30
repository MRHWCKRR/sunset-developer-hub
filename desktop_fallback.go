//go:build !windows && (!darwin || !cgo)

package main

func desktopRun(url string) { browserRun(url) }

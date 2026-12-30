package update

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func run(name string, args ...string) error {
	if b, e := exec.Command(name, args...).CombinedOutput(); e != nil {
		return fmt.Errorf("%s: %w: %s", name, e, strings.TrimSpace(string(b)))
	}
	return nil
}
func copyFile(src, dst string) error {
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	return writeBinary(dst, f)
}
func writeBinary(dst string, r io.Reader) error {
	f, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0755)
	if e != nil {
		return e
	}
	n, e := io.Copy(f, io.LimitReader(r, Limit+1))
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if n == 0 || n > Limit {
		return errors.New("invalid executable size")
	}
	return nil
}
func extractPortable(archive, dst string, a Asset) error {
	name := strings.TrimSuffix(strings.TrimSuffix(a.Name, ".zip"), ".tar.gz")
	if runtime.GOOS == "windows" {
		z, e := zip.OpenReader(archive)
		if e != nil {
			return e
		}
		defer z.Close()
		for _, f := range z.File {
			if f.Name == name+"/SunsetDeveloperHub.exe" && f.Mode().IsRegular() {
				r, e := f.Open()
				if e != nil {
					return e
				}
				defer r.Close()
				return writeBinary(dst, r)
			}
		}
	} else {
		f, e := os.Open(archive)
		if e != nil {
			return e
		}
		defer f.Close()
		g, e := gzip.NewReader(f)
		if e != nil {
			return e
		}
		defer g.Close()
		t := tar.NewReader(io.LimitReader(g, Limit*2))
		for {
			h, e := t.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				return e
			}
			if h.Name == name+"/sunset-developer-hub" && h.Typeflag == tar.TypeReg {
				return writeBinary(dst, t)
			}
		}
	}
	return errors.New("expected executable not found in update")
}
func (m *Manager) install(a Asset) error {
	archive := filepath.Join(m.cache, a.Name)
	if e := verifyFile(archive, a); e != nil {
		return e
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	exe, e = filepath.EvalSymlinks(exe)
	if e != nil {
		return e
	}
	target := exe
	if runtime.GOOS == "darwin" {
		target = filepath.Dir(filepath.Dir(filepath.Dir(exe)))
		if !strings.HasSuffix(target, ".app") || filepath.Base(exe) != "SunsetDeveloperHub" {
			return errors.New("install Sunset Developer Hub in Applications before updating")
		}
	}
	parent := filepath.Dir(target)
	stage, e := os.MkdirTemp(parent, ".sunset-update-")
	if e != nil {
		return fmt.Errorf("installation folder is not writable; move Hub to a writable folder: %w", e)
	}
	done := false
	defer func() {
		if !done {
			os.RemoveAll(stage)
		}
	}()
	next := filepath.Join(stage, filepath.Base(target))
	if runtime.GOOS == "darwin" {
		mount, e := os.MkdirTemp(m.cache, "mount-")
		if e != nil {
			return e
		}
		defer os.Remove(mount)
		if e = run("/usr/bin/hdiutil", "attach", "-readonly", "-nobrowse", "-mountpoint", mount, archive); e != nil {
			return e
		}
		defer run("/usr/bin/hdiutil", "detach", mount)
		if e = run("/usr/bin/ditto", filepath.Join(mount, "Sunset Developer Hub.app"), next); e != nil {
			return e
		}
		if e = run("/usr/bin/codesign", "--verify", "--strict", next); e != nil {
			return e
		}
	} else if e = extractPortable(archive, next, a); e != nil {
		return e
	}
	// Separate helper can replace a running Windows executable after this process quits.
	helper := filepath.Join(stage, "update-helper")
	if runtime.GOOS == "windows" {
		helper += ".exe"
	}
	if e = copyFile(exe, helper); e != nil {
		return e
	}
	cmd := exec.Command(helper, "--sunset-apply-update", target, stage)
	if e = cmd.Start(); e != nil {
		return e
	}
	cmd.Process.Release()
	done = true
	return nil
}

// Apply is invoked by the copied, trusted current executable, after the main instance exits.
func Apply(target, stage string) (result error) {
	target = filepath.Clean(target)
	stage = filepath.Clean(stage)
	if filepath.Dir(stage) != filepath.Dir(target) || !strings.HasPrefix(filepath.Base(stage), ".sunset-update-") {
		return errors.New("invalid update staging folder")
	}
	// If replacement fails, record the error and reopen the original app.
	defer func() {
		if result != nil {
			_ = os.WriteFile(filepath.Join(stage, "install-error.txt"), []byte(result.Error()), 0600)
			if _, e := os.Stat(target); e == nil {
				_ = relaunch(target)
			}
		}
	}()
	next := filepath.Join(stage, filepath.Base(target))
	backup := filepath.Join(stage, "previous")
	time.Sleep(2 * time.Second)
	var e error
	for i := 0; i < 30; i++ {
		e = os.Rename(target, backup)
		if e == nil {
			break
		}
		time.Sleep(time.Second)
	}
	if e != nil {
		return e
	}
	if e = os.Rename(next, target); e != nil {
		_ = os.Rename(backup, target)
		return e
	}
	if e = relaunch(target); e != nil {
		_ = os.Rename(target, next)
		_ = os.Rename(backup, target)
		return e
	}
	_ = os.WriteFile(filepath.Join(stage, "installed"), []byte(filepath.Base(target)), 0600)
	if runtime.GOOS != "windows" {
		_ = os.RemoveAll(stage)
	}
	return nil
}
func relaunch(target string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("/usr/bin/open", "-n", target)
	} else {
		cmd = exec.Command(target)
	}
	if e := cmd.Start(); e != nil {
		return e
	}
	if runtime.GOOS == "darwin" {
		return cmd.Wait()
	}
	return cmd.Process.Release()
}

// Cleanup removes only completed updater staging folders next to this application.
func Cleanup() {
	exe, e := os.Executable()
	if e != nil {
		return
	}
	exe, e = filepath.EvalSymlinks(exe)
	if e != nil {
		return
	}
	target := exe
	if runtime.GOOS == "darwin" {
		target = filepath.Dir(filepath.Dir(filepath.Dir(exe)))
		if !strings.HasSuffix(target, ".app") {
			return
		}
	}
	parent := filepath.Dir(target)
	entries, e := os.ReadDir(parent)
	if e != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), ".sunset-update-") {
			continue
		}
		folder := filepath.Join(parent, entry.Name())
		if b, e := os.ReadFile(filepath.Join(folder, "installed")); e == nil && string(b) == filepath.Base(target) {
			_ = os.RemoveAll(folder)
		}
	}
}

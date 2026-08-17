package singleinstance

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Lock struct {
	ln      net.Listener
	path    string
	pidPath string
}

func Acquire(onActivate func()) (*Lock, error) {
	path, err := socketPath()
	if err != nil {
		return nil, err
	}
	pidPath := path + ".pid"
	_ = os.MkdirAll(filepath.Dir(path), 0o755)

	ln, err := net.Listen("unix", path)
	if err != nil {
		if alive, _ := pidAlive(pidPath); alive {
			c, err2 := net.DialTimeout("unix", path, 500*time.Millisecond)
			if err2 == nil {
				_, _ = c.Write([]byte("activate\n"))
				_ = c.Close()
				return nil, fmt.Errorf("already running")
			}
		}
		_ = os.Remove(path)
		_ = os.Remove(pidPath)
		ln, err = net.Listen("unix", path)
		if err != nil {
			return nil, err
		}
	}
	_ = os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())), 0o644)
	l := &Lock{ln: ln, path: path, pidPath: pidPath}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			buf := make([]byte, 32)
			_, _ = c.Read(buf)
			_ = c.Close()
			if onActivate != nil {
				onActivate()
			}
		}
	}()
	return l, nil
}

func (l *Lock) Close() {
	if l == nil {
		return
	}
	if l.ln != nil {
		_ = l.ln.Close()
	}
	if l.path != "" {
		_ = os.Remove(l.path)
	}
	if l.pidPath != "" {
		_ = os.Remove(l.pidPath)
	}
}

func socketPath() (string, error) {
	if runtime.GOOS == "windows" {
		base := os.TempDir()
		return filepath.Join(base, "portkeeper.lock.sock"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "portkeeper", "instance.sock"), nil
}

func pidAlive(pidPath string) (bool, int) {
	b, err := os.ReadFile(pidPath)
	if err != nil {
		return false, 0
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || pid <= 0 {
		return false, 0
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return false, pid
	}
	if runtime.GOOS == "windows" {
		return true, pid
	}
	if err := p.Signal(syscall.Signal(0)); err != nil {
		return false, pid
	}
	return true, pid
}

//go:build windows && !server

package application

import (
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

var (
	dataPathBrowsersMu sync.Mutex
	// dataPathBrowsers holds, per WebviewDataPath, the browser processes that opened it.
	dataPathBrowsers = map[string]map[uint32]windows.Handle{}
)

func dataPathKey(path string) string {
	return strings.ToLower(filepath.Clean(path))
}

// holdWebviewDataPath records the browser that serves chromium as using path.
func holdWebviewDataPath(path string, chromium *edge.Chromium) error {
	pid, err := chromium.BrowserProcessID()
	if err != nil {
		return err
	}
	return holdDataPathProcess(path, pid)
}

func holdDataPathProcess(path string, pid uint32) error {
	key := dataPathKey(path)
	dataPathBrowsersMu.Lock()
	defer dataPathBrowsersMu.Unlock()
	releaseExitedBrowsersLocked(key)
	if _, held := dataPathBrowsers[key][pid]; held {
		return nil
	}
	process, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return err
	}
	if dataPathBrowsers[key] == nil {
		dataPathBrowsers[key] = map[uint32]windows.Handle{}
	}
	dataPathBrowsers[key][pid] = process
	return nil
}

// releaseExitedBrowsersLocked forgets the browsers of key that exited and reports whether any still runs.
func releaseExitedBrowsersLocked(key string) bool {
	for pid, process := range dataPathBrowsers[key] {
		if state, err := windows.WaitForSingleObject(process, 0); err == nil && state == uint32(windows.WAIT_TIMEOUT) {
			continue
		}
		_ = windows.CloseHandle(process)
		delete(dataPathBrowsers[key], pid)
	}
	if len(dataPathBrowsers[key]) == 0 {
		delete(dataPathBrowsers, key)
		return false
	}
	return true
}

func waitWebviewDataPathReleased(path string, timeout time.Duration) error {
	key := dataPathKey(path)
	deadline := time.Now().Add(timeout)
	for {
		dataPathBrowsersMu.Lock()
		running := releaseExitedBrowsersLocked(key)
		dataPathBrowsersMu.Unlock()
		if !running {
			return nil
		}
		if time.Now().After(deadline) {
			return ErrWebviewDataPathInUse
		}
		time.Sleep(20 * time.Millisecond)
	}
}

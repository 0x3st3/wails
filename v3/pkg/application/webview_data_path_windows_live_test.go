//go:build windows && !server && webview2_data_path_test

package application

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/webview2/pkg/edge"
	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

func pumpFor(timeout time.Duration, done func() bool) bool {
	deadline := time.Now().Add(timeout)
	for !done() {
		if time.Now().After(deadline) {
			return false
		}
		var msg w32.MSG
		for w32.PeekMessage(&msg, 0, 0, 0, 1) {
			w32.TranslateMessage(&msg)
			w32.DispatchMessage(&msg)
		}
		time.Sleep(5 * time.Millisecond)
	}
	return true
}

func openOnDataPath(t *testing.T, path, proxy string) (*edge.Chromium, error) {
	w := newTestMenuWindow(t)
	chromium := edge.NewChromium()
	chromium.DataPath = path
	chromium.AdditionalBrowserArgs = []string{"--proxy-server=" + proxy}
	chromium.SetErrorCallback(func(err error) { t.Errorf("fatal callback: %v", err) })
	if err := chromium.EmbedWithError(w.hwnd); err != nil {
		return nil, err
	}
	if err := holdWebviewDataPath(path, chromium); err != nil {
		t.Fatal(err)
	}
	return chromium, nil
}

// Needs a Windows desktop with the WebView2 runtime: go test -tags webview2_data_path_test -run TestLiveDataPath.
func TestLiveDataPathReopensWithAnotherProxy(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil {
		t.Fatal(err)
	}
	defer windows.CoUninitialize()
	path := filepath.Join(os.TempDir(), "wails-data-path-live", time.Now().Format("150405.000"))

	// Loopback pages skip the proxy, so none has to run.
	cookies := make(chan string, 4)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			return
		}
		value := ""
		if cookie, err := r.Cookie("sid"); err == nil {
			value = cookie.Value
		}
		http.SetCookie(w, &http.Cookie{Name: "sid", Value: "kept", MaxAge: 86400})
		cookies <- value
	}))
	defer site.Close()
	visit := func(chromium *edge.Chromium) (sent string) {
		loaded := false
		chromium.NavigationCompletedCallback = func(*edge.ICoreWebView2, *edge.ICoreWebView2NavigationCompletedEventArgs) { loaded = true }
		chromium.Navigate(site.URL)
		if !pumpFor(20*time.Second, func() bool { return loaded && len(cookies) > 0 }) {
			t.Fatal("the page never loaded")
		}
		return <-cookies
	}

	first, err := openOnDataPath(t, path, "127.0.0.1:9001")
	if err != nil {
		t.Fatal(err)
	}
	if sent := visit(first); sent != "" {
		t.Fatalf("a new profile already sent cookie %q", sent)
	}
	if err := WaitWebviewDataPathReleased(path, 100*time.Millisecond); !errors.Is(err, ErrWebviewDataPathInUse) {
		t.Fatalf("an open window's path was reported free: %v", err)
	}
	_, clash := openOnDataPath(t, path, "127.0.0.1:9002")
	t.Logf("another proxy while the first browser runs: %v", clash)
	if clash == nil {
		t.Fatal("WebView2 accepted two proxies on one path, so waiting is not needed")
	}
	marker := filepath.Join(path, "EBWebView")
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("the session is not kept in the data path: %v", err)
	}

	first.Close()
	released := make(chan error, 1)
	start := time.Now()
	go func() { released <- WaitWebviewDataPathReleased(path, 20*time.Second) }()
	var waitErr error
	if !pumpFor(25*time.Second, func() bool {
		select {
		case waitErr = <-released:
			return true
		default:
			return false
		}
	}) || waitErr != nil {
		t.Fatalf("the closed window's browser never let go of its path: %v", waitErr)
	}
	t.Logf("released after %s", time.Since(start))

	second, err := openOnDataPath(t, path, "127.0.0.1:9002")
	if err != nil {
		t.Fatalf("reopening with another proxy: %v", err)
	}
	if sent := visit(second); sent != "kept" {
		t.Fatalf("the reopened profile sent cookie %q, want the one of the first window", sent)
	}
	second.Close()
}

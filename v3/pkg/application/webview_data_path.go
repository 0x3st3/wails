package application

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

// RemoveWebviewDataPath deletes what windows created with this WebviewDataPath
// stored. On macOS 14+ that includes the WebKit store the path maps to, which
// needs the application to be running.
func RemoveWebviewDataPath(path string) error {
	removeWebviewDataStore(path)
	return os.RemoveAll(path)
}

// webviewDataStoreID maps a WebviewDataPath to the stable UUID WebKit keys a
// persistent data store by, so the same path reopens the same store.
func webviewDataStoreID(path string) string {
	sum := sha256.Sum256([]byte(filepath.Clean(path)))
	b := sum[:16]
	b[6] = (b[6] & 0x0f) | 0x50
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

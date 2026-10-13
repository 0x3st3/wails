package application

import "fmt"

type WebViewProcessError struct {
	WindowName              string
	WindowID                uint
	RuntimeVersion          string
	Kind                    string
	Reason                  string
	ExitCode                int32
	ProcessDescription      string
	FailureReportFolderPath string
}

func (e *WebViewProcessError) Error() string {
	return fmt.Sprintf(
		"WebView2 process failed: window=%q id=%d runtime=%q kind=%s reason=%s exitCode=%d description=%q failureReportFolder=%q",
		e.WindowName,
		e.WindowID,
		e.RuntimeVersion,
		e.Kind,
		e.Reason,
		e.ExitCode,
		e.ProcessDescription,
		e.FailureReportFolderPath,
	)
}

// WebViewRecoveryError reports that a window's WebView2 browser process kept
// failing and the window was left blank after the last recovery attempt.
type WebViewRecoveryError struct {
	WindowName string
	WindowID   uint
	Attempts   int
}

func (e *WebViewRecoveryError) Error() string {
	return fmt.Sprintf(
		"WebView2 recovery gave up: window=%q id=%d attempts=%d; the window stays blank until the application restarts",
		e.WindowName,
		e.WindowID,
		e.Attempts,
	)
}

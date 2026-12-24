//go:build !windows || server

package application

import "time"

func waitWebviewDataPathReleased(string, time.Duration) error { return nil }

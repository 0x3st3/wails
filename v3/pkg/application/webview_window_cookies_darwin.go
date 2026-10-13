//go:build darwin && !ios && !server

package application

/*
#include <stdbool.h>
*/
import "C"

//export cookieWritesFinished
func cookieWritesFinished(windowId C.uint) {
	window, _ := globalApplication.Window.GetByID(uint(windowId))
	webviewWindow, ok := window.(*WebviewWindow)
	if !ok {
		return
	}
	if impl, ok := webviewWindow.impl.(*macosWebviewWindow); ok {
		impl.cookieWritesFinished()
	}
}

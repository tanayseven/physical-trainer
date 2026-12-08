//go:build !linux

package main

import "context"

// WebView2 on Windows is allowed the camera by Wails, and WebKit on macOS asks, with
// the reason in build/darwin/Info.plist. Only Linux's web view needs turning on
func allowCamera(ctx context.Context) {}

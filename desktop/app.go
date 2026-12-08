package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// What the page can ask of the desktop app, as window.go.main.App
type App struct {
	ctx context.Context
}

func newApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// SaveVideo saves a recorded session, an MP4 or WebM video as base64, whichever the web
// view recorded, where it's picked in a save dialog that opens on the videos folder. A
// web view in an app window can't save downloads, as a browser can. It returns where it
// was saved, or nothing if the dialog was closed without picking anywhere
func (a *App) SaveVideo(name string, video string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(video)
	if err != nil {
		return "", err
	}
	ext := filepath.Ext(name)
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:            "Save the recording",
		DefaultDirectory: homeFolder("Movies", "Videos"),
		DefaultFilename:  name,
		Filters:          []runtime.FileFilter{{DisplayName: fmt.Sprintf("Videos (*%s)", ext), Pattern: "*" + ext}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, os.WriteFile(path, data, 0o644)
}

// The first of these folders in the home folder there is, or else the home folder itself
func homeFolder(names ...string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	for _, name := range names {
		folder := filepath.Join(home, name)
		if _, err := os.Stat(folder); err == nil {
			return folder
		}
	}
	return home
}

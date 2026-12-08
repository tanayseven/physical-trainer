// The desktop app for Windows, macOS and Linux: Form Coach, built into frontend/dist, in
// a window of its own, shown by the system's web view (WebView2 on Windows, WebKit on
// macOS, WebKitGTK on Linux) through Wails
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

// The app as `npm run build:desktop` builds it
//
//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

func main() {
	app := newApp()
	err := wails.Run(&options.App{
		Title:     "Form Coach 3D",
		Width:     1440,
		Height:    900,
		MinWidth:  900,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		// The page's own background, so the window doesn't flash white as it loads
		BackgroundColour: &options.RGBA{R: 13, G: 17, B: 23, A: 255},
		OnStartup:        app.startup,
		OnDomReady:       allowCamera,
		Bind:             []interface{}{app},
		Windows: &windows.Options{
			Theme: windows.Dark,
		},
		Mac: &mac.Options{
			Appearance: mac.NSAppearanceNameDarkAqua,
			About: &mac.AboutInfo{
				Title:   "Form Coach 3D",
				Message: "Live workout coaching with a 3D pose skeleton.\nhttps://github.com/tanayseven/physical-trainer",
				Icon:    icon,
			},
		},
		Linux: &linux.Options{
			Icon:        icon,
			ProgramName: "form-coach-3d",
			// The skeleton's drawn with WebGL and the pose found on the GPU where there is one
			WebviewGpuPolicy: linux.WebviewGpuPolicyAlways,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}

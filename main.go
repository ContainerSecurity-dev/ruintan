//go:build wails

// See ADR-002.

package main

import (
	"embed"
	"log"

	"github.com/ContainerSecurity-dev/ruintan/backend/provider/local"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp(local.New())

	err := wails.Run(&options.App{
		Title:            "RuinTan",
		Width:            1024,
		Height:           768,
		MinWidth:         640,
		MinHeight:        480,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		ErrorFormatter:   bridgeError,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}

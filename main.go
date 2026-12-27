package main

import (
	"context"
	"embed"
	"os"
	"smblens/internal/journal"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()
	err := wails.Run(&options.App{
		Title:     "SMBLens",
		Width:     1120,
		Height:    700,
		MinWidth:  560,
		MinHeight: 380,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 10, G: 15, B: 30, A: 255},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
		OnShutdown:       func(ctx context.Context) { journal.Close() },
	})
	if err != nil {
		println("Error:", err.Error())
		os.Exit(1)
	}
}

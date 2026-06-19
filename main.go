package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title: "Temp Overlay",
		Bind:  []interface{}{app},

		AssetServer: &assetserver.Options{
			Assets: assets,
		},
	})

	if err != nil {
		println(err.Error())
	}
}

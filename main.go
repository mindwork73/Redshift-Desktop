package main

import (
	"embed"
	_ "embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

var Version = "0.1.12"

//go:embed all:frontend/dist
var frontend embed.FS

//go:embed assets/geoip-ru.srs
var geoipRu []byte

func main() {
	app := NewApp()
	err := wails.Run(&options.App{
		Title:             "RedShift",
		Width:             420,
		Height:            760,
		MinWidth:          380,
		MinHeight:         620,
		BackgroundColour:  &options.RGBA{R: 8, G: 13, B: 11, A: 255},
		AssetServer:       &assetserver.Options{Assets: frontend},
		OnStartup:         app.startup,
		OnShutdown:        app.shutdown,
		HideWindowOnClose: true,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               "ru.redpillcloud.redshift.desktop",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) { app.showWindow() },
		},
		Bind: []interface{}{app},
		Windows: &windows.Options{
			Theme:                windows.Dark,
			WebviewIsTransparent: false,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}

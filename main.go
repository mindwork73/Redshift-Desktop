package main

import (
	"embed"
	_ "embed"
	"log"
	"os"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

var Version = "0.1.17"

//go:embed all:frontend/dist
var frontend embed.FS

//go:embed assets/geoip-ru.srs
var geoipRu []byte

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--service":
			runService()
			return
		case "--install-service":
			if err := installService(); err != nil {
				log.Fatal(err)
			}
			return
		case "--uninstall-service":
			if err := uninstallService(); err != nil {
				log.Fatal(err)
			}
			return
		}
	}
	if hasArg("--connect") {
		// started by the previous window right before it exits: let it
		// release the single-instance lock first
		time.Sleep(1500 * time.Millisecond)
	}
	app := NewApp()
	startHidden := false
	for _, arg := range os.Args[1:] {
		if arg == "--autostart" {
			startHidden = true
		}
	}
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
		StartHidden:       startHidden,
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

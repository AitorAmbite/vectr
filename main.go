package main

import (
	"embed"
	"log"
	"runtime/debug"

	"github.com/wailsapp/wails/v3/pkg/application"

	"vectr/internal/storage"
	"vectr/services"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	debug.SetGCPercent(50)
	debug.SetMemoryLimit(32 << 20)
	store, err := storage.NewStore()
	if err != nil {
		log.Fatalf("failed to initialize storage: %v", err)
	}
	apiSvc := services.NewAPIService(store)

	if maybeRunDevBridge(apiSvc) {
		return
	}

	app := application.New(application.Options{
		Name:        "VECTR",
		Description: "Fast Enterprise HTTP Client",
		Services: []application.Service{
			application.NewService(apiSvc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "VECTR // HTTP CLIENT",
		Width:            1360,
		Height:           840,
		MinWidth:         960,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(11, 13, 17),
		URL:              "/",
		Linux: application.LinuxWindow{
			WebviewGpuPolicy: application.WebviewGpuPolicyNever,
		},
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

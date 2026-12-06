package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"loccalterm/internal/bootstrap"
	wailsapp "loccalterm/internal/presentation/wails"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	container, err := bootstrap.Build(bootstrap.DataDir())
	if err != nil {
		log.Fatalf("loccalTERM: falha ao iniciar: %v", err)
	}
	svc := wailsapp.NewApp(container)

	app := application.New(application.Options{
		Name:        "loccalTERM",
		Description: "Terminal PTY nativo com assistente de IA local — Matz Suite",
		Services:    []application.Service{application.NewService(svc)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		OnShutdown:  svc.Shutdown,
		Windows:     windowsOptions(),
	})
	container.Sink.Set(func(name string, payload any) { app.Event.Emit(name, payload) })

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "loccalTERM",
		Width:            1320,
		Height:           780,
		MinWidth:         640,
		MinHeight:        400,
		Frameless:        true,
		BackgroundColour: application.NewRGBA(9, 9, 11, 255),
		Windows:          application.WindowsWindow{NonClientRegionSupport: true},
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// windowsOptions habilita a porta de depuracao do WebView2 apenas quando LOCCALTERM_DEBUG_PORT esta definida
// (desenvolvimento e testes automatizados). Sem a variavel, nada e exposto.
func windowsOptions() application.WindowsOptions {
	if p := os.Getenv("LOCCALTERM_DEBUG_PORT"); p != "" {
		return application.WindowsOptions{AdditionalBrowserArgs: []string{"--remote-debugging-port=" + p, "--remote-debugging-address=127.0.0.1"}}
	}
	return application.WindowsOptions{}
}

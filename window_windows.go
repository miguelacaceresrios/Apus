//go:build windows

package main

import (
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// En Windows la ventana es nativa: Wails sobre WebView2, que viene con
// Windows 10 y 11. Las páginas son las mismas que en el navegador y le hablan
// a apus por el mismo mux, pero adentro del proceso: no hay puerto abierto.
//
// APUS_BROWSER=1 vuelve a la ventana del navegador (para comparar o si
// WebView2 falla en alguna máquina).
func nativeWindow() bool { return os.Getenv("APUS_BROWSER") == "" }

// externalLinks hace que un enlace a otro sitio se abra en el navegador de
// siempre y no adentro de la ventana, que es de apus y nada más.
const externalLinks = `
document.addEventListener("click", (e) => {
	const a = e.target.closest && e.target.closest("a[href]");
	if (!a || a.origin === location.origin) return;
	e.preventDefault();
	fetch("/api/open-url", { method: "POST", headers: { "X-Apus": "1", "Content-Type": "application/json" }, body: JSON.stringify({ url: a.href }) });
}, true);`

func (s *uiServer) runNative(h http.Handler, size string) int {
	w, ht := 1280, 780
	if a, b, ok := strings.Cut(size, ","); ok {
		if n, err := strconv.Atoi(a); err == nil {
			w = n
		}
		if n, err := strconv.Atoi(b); err == nil {
			ht = n
		}
	}
	start := s.start
	if start == "" {
		start = "/"
	}

	var win *application.WebviewWindow
	app := application.New(application.Options{
		Name:   s.title,
		Icon:   s.iconPNG,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Assets: application.AssetOptions{Handler: h, DisableLogging: true},
		Windows: application.WindowsOptions{
			// Los datos de WebView2 (caché, la foto de la biblioteca) junto al
			// resto de lo de apus, y no en una carpeta suelta.
			WebviewUserDataPath: filepath.Join(filepath.Dir(ledgerPath()), "webview", s.app),
		},
		// Abrir apus dos veces trae al frente la ventana que ya está.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "apus." + s.app,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if win != nil {
					win.Restore()
					win.Show()
					win.Focus()
				}
			},
		},
	})
	win = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            s.title,
		Width:            w,
		Height:           ht,
		MinWidth:         900,
		MinHeight:        600,
		URL:              start,
		JS:               externalLinks,
		BackgroundColour: application.NewRGB(11, 13, 18),
		InitialPosition:  application.WindowCentered,
	})
	if err := app.Run(); err != nil {
		return dieMsg(codeRepo, "no pude abrir la ventana: "+firstLine(err.Error()),
			"probá con APUS_BROWSER=1 para usar el navegador")
	}
	return codeOK
}

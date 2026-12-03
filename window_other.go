//go:build !windows

package main

import "net/http"

// Fuera de Windows la ventana sigue siendo la del navegador: Wails ahí
// necesita CGO y las bibliotecas de WebKit, y apus se compila sin CGO.
func nativeWindow() bool { return false }

func (s *uiServer) runNative(http.Handler, string) int { return codeOK }

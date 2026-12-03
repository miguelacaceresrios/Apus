package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// En la ventana nativa no hay puerto ni token: solo la ventana llega al mux.
// Igual se exige la cabecera propia y que nada venga de otro origen, por si
// alguna vez se abre un sitio adentro.
func TestVentanaNativa(t *testing.T) {
	entorno(t)
	s := newUIServer("apus", uiHTML, uiIcon, false)
	s.native = true
	s.pages = map[string][]byte{"/biblioteca": libraryHTML}
	mux := s.mux(func(mux *http.ServeMux) { s.libraryRoutes(mux) })

	pedir := func(method, path, body string, header map[string]string) int {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host = "wails.localhost"
		for k, v := range header {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w.Code
	}
	propio := map[string]string{"X-Apus": "1", "Origin": "http://wails.localhost"}

	if c := pedir("GET", "/biblioteca", "", nil); c != http.StatusOK {
		t.Fatalf("la página, sin token: %d", c)
	}
	if c := pedir("GET", "/api/library", "", propio); c != http.StatusOK {
		t.Fatalf("la API desde la ventana: %d", c)
	}
	if c := pedir("GET", "/api/library", "", map[string]string{"X-Apus": "1"}); c != http.StatusOK {
		t.Fatalf("la API sin Origin (un GET de la misma página): %d", c)
	}
	if c := pedir("GET", "/api/library", "", map[string]string{"Origin": "http://wails.localhost"}); c != http.StatusForbidden {
		t.Fatalf("sin X-Apus debería rechazarse: %d", c)
	}
	if c := pedir("GET", "/api/library", "", map[string]string{"X-Apus": "1", "Origin": "https://evil.example"}); c != http.StatusForbidden {
		t.Fatalf("desde otro origen debería rechazarse: %d", c)
	}
	for _, u := range []string{"file:///C:/Windows/System32/calc.exe", "javascript:alert(1)", "C:\\x.exe", "https://"} {
		if c := pedir("POST", "/api/open-url", `{"url":"`+strings.ReplaceAll(u, `\`, `\\`)+`"}`, propio); c != http.StatusBadRequest {
			t.Fatalf("/api/open-url con %q debería rechazarse: %d", u, c)
		}
	}
}

// Sin la ventana nativa (--no-open, otros sistemas) todo sigue pidiendo el token.
func TestVentanaNavegadorPideToken(t *testing.T) {
	entorno(t)
	s := newUIServer("apus", uiHTML, uiIcon, false)
	s.host, s.cookie = "127.0.0.1:7373", "apus_7373"
	mux := s.mux(func(mux *http.ServeMux) { s.libraryRoutes(mux) })
	r := httptest.NewRequest("GET", "/api/library", nil)
	r.Host = s.host
	r.Header.Set("X-Apus", "1")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("sin cookie debería rechazarse: %d", w.Code)
	}
}

// Las rutas comunes y las de cada app no pueden pisarse: http.ServeMux entra
// en pánico al armarse, y la ventana no abriría.
func TestRutasSinChoques(t *testing.T) {
	for _, c := range []struct {
		name   string
		routes func(s *uiServer) func(*http.ServeMux)
	}{
		{"apus", func(s *uiServer) func(*http.ServeMux) { return s.apusRoutes }},
		{"aerodramus", func(s *uiServer) func(*http.ServeMux) { return s.aeroRoutes }},
	} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: %v", c.name, r)
				}
			}()
			s := newUIServer(c.name, uiHTML, uiIcon, false)
			s.mux(c.routes(s))
		}()
	}
}

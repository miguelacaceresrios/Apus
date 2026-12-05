package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed ui/library.html
var libraryHTML []byte

// La biblioteca vive en la misma ventana que "Subir": es otra página del
// mismo servidor, con el mismo token, así cerrar una no apaga la otra.
func (s *uiServer) libraryRoutes(mux *http.ServeMux) {
	s.pages = map[string][]byte{"/biblioteca": libraryHTML}
	mux.HandleFunc("/biblioteca", s.index)
	mux.HandleFunc("/cover", s.cover)
	mux.HandleFunc("/api/library", s.guard(s.apiLibrary))
	mux.HandleFunc("/api/library/send", s.guard(s.apiLibrarySend))
	mux.HandleFunc("/api/library/cover", s.guard(s.apiLibraryCover))
	mux.HandleFunc("/api/library/github", s.guard(s.apiLibraryGitHub))
}

type libraryRequest struct {
	Action string       `json:"action"`
	Dir    string       `json:"dir"`
	Dirs   []string     `json:"dirs"`
	Color  string       `json:"color"`
	Prefs  LibraryPrefs `json:"prefs"`
	URL    string       `json:"url"`
}

// apiLibrary: GET devuelve la biblioteca; POST la cambia según action.
func (s *uiServer) apiLibrary(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.writeLibrary(w)
		return
	}
	var req libraryRequest
	if !decode(w, r, &req) {
		return
	}
	var err error
	switch req.Action {
	case "scan":
		s.libraryScan(w, req.Dir)
		return
	case "add-many":
		var failed []string
		for _, d := range req.Dirs {
			if _, e := AddProject(d); e != nil {
				failed = append(failed, filepath.Base(d)+": "+e.Error())
			}
		}
		if len(failed) > 0 {
			err = errors.New("no pude agregar " + strings.Join(failed, "; "))
		}
	case "add":
		_, err = AddProject(req.Dir)
	case "clone":
		_, err = CloneRepo(req.URL, homeFor())
	case "pick":
		start := req.Dir
		if start == "" && len(s.bases) > 0 {
			start = s.bases[0]
		}
		var dir string
		if dir, err = pickFolder(start); err == nil && dir != "" {
			_, err = AddProject(dir)
		}
	case "move":
		var failed []string
		for _, d := range req.Dirs {
			if _, e := MoveToHome(d); e != nil {
				failed = append(failed, e.Error())
			}
		}
		if len(failed) > 0 {
			err = errors.New(strings.Join(failed, "; "))
		}
	case "pick-home":
		var dir string
		if dir, err = pickFolder(homeFor()); err == nil && dir != "" {
			err = SetHome(dir)
		}
	case "open-home":
		home := homeFor()
		if err = os.MkdirAll(home, 0o755); err == nil {
			err = openFolder(home)
		}
	case "remove":
		err = RemoveProject(req.Dir)
	case "color":
		err = SetColor(req.Dir, req.Color)
	case "reset-cover":
		err = ResetCover(req.Dir)
	case "prefs":
		_, err = SetPrefs(req.Prefs)
	case "code":
		err = s.libraryOpen(req.Dir, true)
	case "folder":
		err = s.libraryOpen(req.Dir, false)
	default:
		err = fmt.Errorf("acción desconocida: %q", req.Action)
	}
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	s.writeLibrary(w)
}

// libraryScan abre el selector de carpetas (en el Escritorio, si no se dice
// otra) y devuelve los repos que hay debajo, para elegir cuáles agregar.
func (s *uiServer) libraryScan(w http.ResponseWriter, start string) {
	if start == "" {
		start = defaultScanBase()
	}
	dir, err := pickFolder(start)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	if dir == "" {
		writeJSON(w, http.StatusOK, map[string]any{"cancelled": true})
		return
	}
	found, err := ScanForProjects(dir)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"base": dir, "candidates": found})
}

func (s *uiServer) writeLibrary(w http.ResponseWriter) {
	items, prefs, err := Library()
	if err != nil {
		badRequest(w, "no pude leer la biblioteca: "+err.Error())
		return
	}
	if items == nil {
		items = []LibraryItem{}
	}
	s.mu.Lock()
	login := s.login
	s.mu.Unlock()
	if login == "" {
		login = guessLogin(items)
	}
	avatar := ""
	if login != "" {
		// La imagen pública del perfil: no hace falta token ni API.
		avatar = "https://github.com/" + login + ".png?size=160"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"projects": items, "prefs": prefs, "home": projectsHome(prefs), "login": login, "avatar": avatar, "file": libraryPath(),
	})
}

// libraryProject busca dir en la biblioteca: la página solo puede actuar
// sobre carpetas que ya están anotadas.
func libraryProject(dir string) (*LibraryProject, error) {
	lib, err := loadLibrary()
	if err != nil {
		return nil, err
	}
	p := lib.find(strings.TrimSpace(dir))
	if p == nil {
		return nil, errors.New("ese proyecto no está en la biblioteca")
	}
	return p, nil
}

// apiLibrarySend sube un proyecto de la biblioteca a su propio remoto: el
// mismo vuelo que "Subir", sin pedir la URL porque ya la tiene.
func (s *uiServer) apiLibrarySend(w http.ResponseWriter, r *http.Request) {
	var req sendRequest
	if !decode(w, r, &req) {
		return
	}
	p, err := libraryProject(req.Dir)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	url := req.URL
	if url == "" {
		url = Inspect(p.Dir).RemoteURL
	}
	if url == "" {
		res := &Result{}
		flight(w, p.Dir, res, fail(codeUsage, "este proyecto no tiene remoto").
			withHint("pegá la URL del repo para conectarlo").withReason("noremote"))
		return
	}
	res, err := Send(p.Dir, url)
	if err == nil {
		MarkSent(p.Dir)
	}
	flight(w, p.Dir, res, err)
}

// apiLibraryCover recibe una imagen soltada sobre un proyecto, tal cual (el
// cuerpo es la imagen, el tipo va en Content-Type).
func (s *uiServer) apiLibraryCover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "solo POST", http.StatusMethodNotAllowed)
		return
	}
	p, err := libraryProject(r.URL.Query().Get("dir"))
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, maxCoverBytes+1))
	if err != nil {
		badRequest(w, "no pude leer la imagen: "+err.Error())
		return
	}
	if err := SaveCover(p.Dir, data, r.Header.Get("Content-Type")); err != nil {
		badRequest(w, err.Error())
		return
	}
	s.writeLibrary(w)
}

// cover entrega la portada de un proyecto. La pide un <img>, que no puede
// mandar la cabecera X-Apus: alcanza con la cookie y el Host, y solo sirve
// imágenes de proyectos de la biblioteca.
func (s *uiServer) cover(w http.ResponseWriter, r *http.Request) {
	if !s.allowed(r) {
		http.Error(w, "sin permiso", http.StatusForbidden)
		return
	}
	p, err := libraryProject(r.URL.Query().Get("dir"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	path := coverFor(p)
	if path == "" {
		http.NotFound(w, r)
		return
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) > maxCoverBytes {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", coverExts[strings.ToLower(filepath.Ext(path))])
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Un SVG abierto solo no debe correr nada.
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	// La página pide la imagen con ?v=: cambia cuando cambia la portada.
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.Write(data)
}

// libraryOpen abre la carpeta de un proyecto en VS Code o en el explorador.
func (s *uiServer) libraryOpen(dir string, code bool) error {
	p, err := libraryProject(dir)
	if err != nil {
		return err
	}
	if _, err := cleanDir(p.Dir); err != nil {
		return err
	}
	if code {
		for _, c := range codeBinaries() {
			cmd := exec.Command(c, p.Dir)
			noConsole(cmd)
			if cmd.Start() == nil {
				go cmd.Wait()
				return nil
			}
		}
		return errors.New("no encontré VS Code: instalalo o agregá 'code' al PATH")
	}
	return openFolder(p.Dir)
}

// homeFor es la carpeta de proyectos según lo guardado en la biblioteca.
func homeFor() string {
	lib, err := loadLibrary()
	if err != nil {
		return defaultHome()
	}
	return projectsHome(lib.Prefs)
}

// openFolder abre una carpeta en el explorador del sistema.
func openFolder(dir string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	noConsole(cmd)
	if err := cmd.Start(); err != nil {
		return errors.New("no pude abrir la carpeta: " + firstLine(err.Error()))
	}
	go cmd.Wait()
	return nil
}

// codeBinaries son los VS Code instalados que existen, del más probable al
// menos.
func codeBinaries() []string {
	var candidates []string
	if runtime.GOOS == "windows" {
		candidates = append(candidates,
			filepath.Join(os.Getenv("LOCALAPPDATA"), `Programs\Microsoft VS Code\Code.exe`),
			filepath.Join(os.Getenv("ProgramFiles"), `Microsoft VS Code\Code.exe`))
	}
	if p, err := exec.LookPath("code"); err == nil {
		candidates = append(candidates, p)
	}
	var out []string
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			out = append(out, c)
		}
	}
	return out
}

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// png1 es un PNG de 1×1: alcanza para que apus lo tome como imagen.
var png1 = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89\x00\x00\x00\rIDATx\x9cc\xf8\xff\xff?\x00\x05\xfe\x02\xfe\xa7\x9a\xa0\xa0\x00\x00\x00\x00IEND\xaeB`\x82")

func escribir(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFindCoverOrden(t *testing.T) {
	dir := t.TempDir()
	if got := findCover(dir); got != "" {
		t.Fatalf("sin imágenes no debería haber portada, dio %s", got)
	}
	escribir(t, filepath.Join(dir, "assets", "logo.png"), png1)
	if got := findCover(dir); !strings.HasSuffix(got, filepath.Join("assets", "logo.png")) {
		t.Fatalf("esperaba assets/logo.png, dio %s", got)
	}
	// Un ícono gana sobre un logo, y el .png sobre el .ico.
	escribir(t, filepath.Join(dir, "icon.ico"), png1)
	escribir(t, filepath.Join(dir, "icon.png"), png1)
	if got := findCover(dir); got != filepath.Join(dir, "icon.png") {
		t.Fatalf("esperaba icon.png, dio %s", got)
	}
	// Una portada explícita gana sobre todo.
	escribir(t, filepath.Join(dir, ".apus", "cover.jpg"), png1)
	if got := findCover(dir); got != filepath.Join(dir, ".apus", "cover.jpg") {
		t.Fatalf("esperaba .apus/cover.jpg, dio %s", got)
	}
}

func TestFindCoverReadmeYGodot(t *testing.T) {
	dir := t.TempDir()
	escribir(t, filepath.Join(dir, "README.md"), []byte(
		"![badge](https://img.shields.io/x.svg)\n![fuera](../../secreto.png)\n<img src=\"docs/shot.png?raw=1\" width=\"300\">\n"))
	escribir(t, filepath.Join(filepath.Dir(dir), "secreto.png"), png1)
	escribir(t, filepath.Join(dir, "docs", "shot.png"), png1)
	if got := findCover(dir); got != filepath.Join(dir, "docs", "shot.png") {
		t.Fatalf("esperaba la imagen local del README, dio %s", got)
	}

	godot := t.TempDir()
	escribir(t, filepath.Join(godot, "project.godot"), []byte("[application]\nconfig/icon=\"res://art/icono.svg\"\n"))
	escribir(t, filepath.Join(godot, "art", "icono.svg"), []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"/>"))
	if got := findCover(godot); got != filepath.Join(godot, "art", "icono.svg") {
		t.Fatalf("esperaba el ícono de project.godot, dio %s", got)
	}
}

func TestInsideNoSeEscapa(t *testing.T) {
	dir := t.TempDir()
	for _, rel := range []string{"../x.png", "/etc/passwd", "a/../../x.png", "", "//server/share/x.png"} {
		if _, ok := inside(dir, rel); ok {
			t.Errorf("inside(%q) debería rechazarse", rel)
		}
	}
	if p, ok := inside(dir, "./a/b.png"); !ok || p != filepath.Join(dir, "a", "b.png") {
		t.Errorf("inside(./a/b.png) = %q, %v", p, ok)
	}
}

func TestDetectLang(t *testing.T) {
	cases := []struct {
		files []string
		want  string
	}{
		{[]string{"go.mod"}, "Go"},
		{[]string{"package.json", "tsconfig.json"}, "TypeScript"},
		{[]string{"package.json"}, "JavaScript"},
		{[]string{"go.mod", "Cargo.toml", "pyproject.toml"}, "Go + Rust"},
		{[]string{"App.csproj"}, "C#"},
		{[]string{"project.godot"}, "Godot"},
		{nil, ""},
	}
	for _, c := range cases {
		dir := t.TempDir()
		for _, f := range c.files {
			escribir(t, filepath.Join(dir, f), []byte("x"))
		}
		if got := detectLang(dir); got != c.want {
			t.Errorf("%v: detectLang = %q, quería %q", c.files, got, c.want)
		}
	}
}

func TestBibliotecaAgregarYQuitar(t *testing.T) {
	tmp := entorno(t)
	a := carpeta(t, tmp, "Cicada", "a.txt")

	if _, err := AddProject("relativa"); err == nil {
		t.Fatal("una ruta relativa no debería entrar")
	}
	if _, err := AddProject(filepath.Join(tmp, "no-existe")); err == nil {
		t.Fatal("una carpeta que no existe no debería entrar")
	}
	if nueva, err := AddProject(a); err != nil || !nueva {
		t.Fatalf("AddProject: nueva=%v err=%v", nueva, err)
	}
	if nueva, _ := AddProject(a + string(filepath.Separator)); nueva {
		t.Fatal("la misma carpeta no debería entrar dos veces")
	}

	items, prefs, err := Library()
	if err != nil || len(items) != 1 {
		t.Fatalf("Library: %d proyectos, err=%v", len(items), err)
	}
	if prefs.Theme != themeCentrado || prefs.Fondo != fondoFluido || prefs.SinReflejo {
		t.Errorf("preferencias por defecto inesperadas: %+v", prefs)
	}
	it := items[0]
	if it.Name != "Cicada" || it.State != stateNoRepo || it.IsRepo || !hexColor.MatchString(it.Color) {
		t.Errorf("proyecto inesperado: %+v", it)
	}

	if err := RemoveProject(a); err != nil {
		t.Fatal(err)
	}
	if items, _, _ := Library(); len(items) != 0 {
		t.Fatalf("quedaron %d proyectos", len(items))
	}
	if _, err := os.Stat(a); err != nil {
		t.Fatal("quitar de la biblioteca no debe tocar la carpeta")
	}
}

func TestBibliotecaSubcarpetaEsElRepo(t *testing.T) {
	tmp := entorno(t)
	repo := carpeta(t, tmp, "repo", "a.txt")
	sh(t, repo, "git", "init", "-q")
	sub := carpeta(t, repo, "src", "b.txt")
	if _, err := AddProject(sub); err != nil {
		t.Fatal(err)
	}
	items, _, _ := Library()
	if len(items) != 1 || !samePath(items[0].Dir, repo) {
		t.Fatalf("esperaba el repo de afuera, quedó %+v", items)
	}
}

func TestBibliotecaEstados(t *testing.T) {
	tmp := entorno(t)
	remoto := bare(t, tmp, "remoto.git")
	dir := carpeta(t, tmp, "proyecto", "a.txt")
	if _, err := Send(dir, remoto); err != nil {
		t.Fatal(err)
	}
	if err := MarkSent(dir); err != nil { // lo que se sube entra solo
		t.Fatal(err)
	}
	estado := func() LibraryItem {
		t.Helper()
		items, _, err := Library()
		if err != nil || len(items) != 1 {
			t.Fatalf("Library: %v %v", items, err)
		}
		return items[0]
	}
	if it := estado(); it.State != stateOK || it.LastSent == "" || it.LastCommit == "" || it.Branch != "main" {
		t.Fatalf("recién subido debería estar al día: %+v", it)
	}

	escribir(t, filepath.Join(dir, "b.txt"), []byte("b"))
	if it := estado(); it.State != statePending || it.Changes != 1 {
		t.Fatalf("con un archivo nuevo debería estar pendiente: %+v", it)
	}

	// Un crítico pendiente en el log de apus-guard manda sobre todo.
	err := withLedger(func(l *ledgerFile) bool {
		l.Entries = append(l.Entries, &Entry{Repo: dir, ID: "x", Severity: sevCritical, Status: statusPending})
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	if it := estado(); it.State != stateBlocked || it.Secrets != 1 {
		t.Fatalf("con un secreto pendiente debería estar bloqueado: %+v", it)
	}

	os.RemoveAll(dir)
	if it := estado(); it.State != stateMissing || it.Exists {
		t.Fatalf("sin carpeta debería figurar como que ya no está: %+v", it)
	}
}

func TestBibliotecaPortadaPropia(t *testing.T) {
	tmp := entorno(t)
	dir := carpeta(t, tmp, "Atta", "a.txt")
	escribir(t, filepath.Join(dir, "icon.png"), png1)
	if _, err := AddProject(dir); err != nil {
		t.Fatal(err)
	}
	if err := SaveCover(dir, []byte("<html>"), "text/html"); err == nil {
		t.Fatal("un HTML no debería aceptarse como portada")
	}
	if err := SaveCover(dir, png1, "image/png"); err != nil {
		t.Fatal(err)
	}
	lib, _ := loadLibrary()
	own := lib.find(dir).Cover
	if !strings.HasPrefix(own, coversDir()) || coverFor(lib.find(dir)) != own {
		t.Fatalf("la portada elegida debería ser una copia en %s, es %q", coversDir(), own)
	}
	if err := ResetCover(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(own); !os.IsNotExist(err) {
		t.Fatal("volver a la del proyecto debería borrar la copia")
	}
	lib, _ = loadLibrary()
	if got := coverFor(lib.find(dir)); got != filepath.Join(dir, "icon.png") {
		t.Fatalf("esperaba el ícono del proyecto, dio %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "icon.png")); err != nil {
		t.Fatal("la imagen del proyecto nunca se borra")
	}
}

func TestBibliotecaColorYPrefs(t *testing.T) {
	tmp := entorno(t)
	dir := carpeta(t, tmp, "Newt", "a.txt")
	AddProject(dir)
	if err := SetColor(dir, "rojo"); err == nil {
		t.Fatal("un color que no es #rrggbb no debería aceptarse")
	}
	if err := SetColor(dir, "#AA3300"); err != nil {
		t.Fatal(err)
	}
	if items, _, _ := Library(); items[0].Color != "#aa3300" {
		t.Fatalf("color = %s", items[0].Color)
	}
	p, err := SetPrefs(LibraryPrefs{Theme: "inventado", Fondo: fondoOscuro, SinReflejo: true})
	if err != nil || p.Theme != themeCentrado || p.Fondo != fondoOscuro || !p.SinReflejo {
		t.Fatalf("SetPrefs = %+v, %v", p, err)
	}
}

func TestBibliotecaArchivoRoto(t *testing.T) {
	tmp := entorno(t)
	escribir(t, libraryPath(), []byte("{esto no es json"))
	items, _, err := Library()
	if err != nil || len(items) != 0 {
		t.Fatalf("un archivo roto debería empezar de cero: %v %v", items, err)
	}
	matches, _ := filepath.Glob(filepath.Join(tmp, "library.json.roto-*"))
	if len(matches) != 1 {
		t.Fatal("el archivo roto debería guardarse aparte, no pisarse")
	}
}

// Con BOM (como lo guarda PowerShell 5) sigue siendo la misma biblioteca.
func TestBibliotecaConBOM(t *testing.T) {
	tmp := entorno(t)
	dir := carpeta(t, tmp, "Sepia", "a.txt")
	escribir(t, libraryPath(), []byte("\uFEFF"+`{"version":1,"prefs":{"theme":"select"},"projects":[{"dir":`+strconvQuote(dir)+`}]}`))
	items, prefs, err := Library()
	if err != nil || len(items) != 1 || prefs.Theme != "select" {
		t.Fatalf("con BOM: %v %+v %v", items, prefs, err)
	}
	if m, _ := filepath.Glob(filepath.Join(tmp, "library.json.roto-*")); len(m) != 0 {
		t.Fatal("con BOM no es un archivo roto")
	}
}

func strconvQuote(s string) string { b, _ := json.Marshal(s); return string(b) }

func TestGuessLogin(t *testing.T) {
	items := []LibraryItem{
		{RemoteURL: "https://github.com/miguel/apus.git"},
		{RemoteURL: "git@github.com:miguel/cicada.git"},
		{RemoteURL: "https://github.com/otro/x"},
		{RemoteURL: "https://gitlab.com/miguel/y"},
	}
	if got := guessLogin(items); got != "miguel" {
		t.Fatalf("guessLogin = %q", got)
	}
	if got := guessLogin(nil); got != "" {
		t.Fatalf("sin remotos no hay usuario, dio %q", got)
	}
}

// La portada solo se sirve con la cookie de la ventana y solo de proyectos de
// la biblioteca.
func TestCoverHTTP(t *testing.T) {
	tmp := entorno(t)
	dir := carpeta(t, tmp, "Sepia", "a.txt")
	escribir(t, filepath.Join(dir, "icon.svg"), []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"/>"))
	AddProject(dir)
	fuera := carpeta(t, tmp, "fuera", "a.txt")
	escribir(t, filepath.Join(fuera, "icon.png"), png1)

	s := newUIServer("apus", uiHTML, uiIcon, false)
	s.host, s.cookie = "127.0.0.1:7373", "apus_7373"
	mux := http.NewServeMux()
	s.libraryRoutes(mux)

	pedir := func(dirParam string, conCookie bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/cover?dir="+dirParam, nil)
		r.Host = s.host
		if conCookie {
			r.AddCookie(&http.Cookie{Name: s.cookie, Value: s.token})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if w := pedir(dir, false); w.Code != http.StatusForbidden {
		t.Fatalf("sin cookie: %d", w.Code)
	}
	if w := pedir(fuera, true); w.Code != http.StatusNotFound {
		t.Fatalf("un proyecto fuera de la biblioteca no debería servirse: %d", w.Code)
	}
	w := pedir(dir, true)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/svg+xml" ||
		!strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("portada: %d %v", w.Code, w.Header())
	}

	// /api/library pide además la cabecera X-Apus.
	r := httptest.NewRequest("GET", "/api/library", nil)
	r.Host = s.host
	r.AddCookie(&http.Cookie{Name: s.cookie, Value: s.token})
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("sin X-Apus: %d", w.Code)
	}
	r.Header.Set("X-Apus", "1")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	var body struct {
		Projects []LibraryItem `json:"projects"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || len(body.Projects) != 1 || !body.Projects[0].Cover {
		t.Fatalf("/api/library: %d %s", w.Code, w.Body.String())
	}

	// La página de la biblioteca se sirve con la misma cookie.
	r = httptest.NewRequest("GET", "/biblioteca", nil)
	r.Host = s.host
	r.AddCookie(&http.Cookie{Name: s.cookie, Value: s.token})
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte("PROJECT SELECT")) {
		t.Fatalf("/biblioteca: %d", w.Code)
	}
}

// Subir desde la terminal (y desde la extensión, que usa la terminal) anota el
// proyecto en la biblioteca; un dry-run no.
func TestSubirPorTerminalEntraALaBiblioteca(t *testing.T) {
	tmp := entorno(t)
	remoto := bare(t, tmp, "remoto.git")
	dir := carpeta(t, tmp, "proyecto", "a.txt")
	if _, err := Send(dir, remoto); err != nil {
		t.Fatal(err)
	}
	escribir(t, filepath.Join(dir, "b.txt"), []byte("b"))
	if code, _ := vuelo(t, dir, "--dry-run"); code != codeOK {
		t.Fatalf("dry-run: código %d", code)
	}
	if items, _, _ := Library(); len(items) != 0 {
		t.Fatal("un dry-run no debería anotar nada")
	}
	if code, _ := vuelo(t, dir, "-m", "b"); code != codeOK {
		t.Fatalf("subida: código %d", code)
	}
	items, _, _ := Library()
	if len(items) != 1 || !samePath(items[0].Dir, dir) || items[0].LastSent == "" {
		t.Fatalf("la subida debería anotar el proyecto: %+v", items)
	}
}

func TestLibraryCLI(t *testing.T) {
	tmp := entorno(t)
	base := carpeta(t, tmp, "Escritorio")
	a := carpeta(t, base, "Apus", "go.mod")
	sh(t, a, "git", "init", "-q")
	b := carpeta(t, filepath.Join(base, "juegos"), "Koishi", "project.godot")
	sh(t, b, "git", "init", "-q")
	carpeta(t, filepath.Join(a, "node_modules"), "dep", "x") // no se entra en un repo
	quiet = true
	defer func() { quiet = false }()

	found, err := ScanForProjects(base)
	if err != nil || len(found) != 2 {
		t.Fatalf("ScanForProjects: %+v %v", found, err)
	}
	if code := cmdLibrary([]string{"add", a}); code != codeOK {
		t.Fatalf("add: código %d", code)
	}
	found, _ = ScanForProjects(base)
	for _, c := range found {
		if samePath(c.Dir, a) != c.InLibrary {
			t.Errorf("%s: inLibrary=%v", c.Name, c.InLibrary)
		}
		if c.Name == "Koishi" && c.Lang != "Godot" {
			t.Errorf("Koishi: lang=%q", c.Lang)
		}
	}
	if code := cmdLibrary([]string{"scan", base}); code != codeOK {
		t.Fatalf("scan: código %d", code)
	}
	if items, _, _ := Library(); len(items) != 2 {
		t.Fatalf("después de scan esperaba 2 proyectos, hay %d", len(items))
	}
	if code := cmdLibrary([]string{"remove", b}); code != codeOK {
		t.Fatalf("remove: código %d", code)
	}
	if code := cmdLibrary([]string{"add"}); code != codeUsage {
		t.Fatalf("add sin carpeta: código %d", code)
	}
	if code := cmdLibrary([]string{"volar"}); code != codeUsage {
		t.Fatalf("subcomando desconocido: código %d", code)
	}
	if code := cmdLibrary([]string{"add", filepath.Join(tmp, "no-existe")}); code != codeRepo {
		t.Fatalf("carpeta inexistente: código %d", code)
	}
}

// quickRepo tiene que ver lo mismo que LoadRepo: la biblioteca usa la lectura
// rápida y el resto de apus la completa, y un estado distinto entre las dos
// sería un "al día" que no lo está.
func TestQuickRepoIgualALoadRepo(t *testing.T) {
	tmp := entorno(t)
	remoto := bare(t, tmp, "remoto.git")
	otro := bare(t, tmp, "otro.git")
	dir := carpeta(t, tmp, "proyecto", "a.txt", "b.txt")
	sh(t, dir, "git", "init", "-q")

	igual := func(paso string) {
		t.Helper()
		want, err := LoadRepo(dir)
		if err != nil {
			t.Fatalf("%s: LoadRepo: %v", paso, err)
		}
		got, last, ok := quickRepo(dir)
		if !ok {
			t.Fatalf("%s: quickRepo no lo tomó como repo", paso)
		}
		rutas := func(r *Repo) string {
			var p []string
			for _, f := range r.Files {
				p = append(p, f.Index+f.Work+" "+f.Path+" <"+f.Origin)
			}
			sort.Strings(p)
			return strings.Join(p, " | ")
		}
		type foto struct {
			Branch, Upstream, Remote, RemoteURL, Summary, Files string
			Detached, HasHead                                   bool
			Ahead                                               int
		}
		de := func(r *Repo) foto {
			return foto{r.Branch, r.Upstream, r.Remote, r.RemoteURL, r.Summary(), rutas(r), r.Detached, r.HasHead, r.Ahead}
		}
		if g, w := de(got), de(want); g != w {
			t.Fatalf("%s:\n quickRepo %+v\n LoadRepo  %+v", paso, g, w)
		}
		if want.HasHead != (last != "") {
			t.Fatalf("%s: último commit %q con HasHead=%v", paso, last, want.HasHead)
		}
	}

	igual("vacío, con archivos sin seguir")
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "uno")
	igual("con un commit y sin remoto")
	sh(t, dir, "git", "remote", "add", "otro", otro)
	igual("un solo remoto, que no es origin")
	sh(t, dir, "git", "remote", "add", "origin", remoto)
	igual("con origin y la rama sin publicar")
	t.Setenv("APUS_REMOTE", "no-existe")
	igual("APUS_REMOTE apunta a un remoto que no está")
	t.Setenv("APUS_REMOTE", "otro")
	igual("APUS_REMOTE elige otro")
	t.Setenv("APUS_REMOTE", "")
	sh(t, dir, "git", "push", "-qu", "origin", "main")
	igual("publicada y al día")

	escribir(t, filepath.Join(dir, "c.txt"), []byte("c"))
	sh(t, dir, "git", "commit", "-qam", "dos", "--allow-empty")
	escribir(t, filepath.Join(dir, "a.txt"), []byte("cambiado"))
	escribir(t, filepath.Join(dir, "con espacio.txt"), []byte("x"))
	sh(t, dir, "git", "mv", "b.txt", "b renombrado.txt")
	igual("un commit sin subir, un cambio, un rename y archivos nuevos")

	sh(t, dir, "git", "config", "branch.main.merge", "refs/heads/borrada")
	igual("upstream configurado que ya no existe")
	sh(t, dir, "git", "config", "branch.main.merge", "refs/heads/main")

	sh(t, dir, "git", "checkout", "-q", "--detach")
	igual("HEAD suelto")

	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := quickRepo(sub); ok {
		t.Fatal("una subcarpeta de un repo no es la raíz de un repo")
	}
	if _, _, ok := quickRepo(t.TempDir()); ok {
		t.Fatal("una carpeta común no es un repo")
	}
}

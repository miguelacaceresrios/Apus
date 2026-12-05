package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// La biblioteca: los proyectos que apus conoce, para verlos todos juntos y
// subir cualquiera sin volver a elegir la carpeta. Es un archivo JSON por
// máquina, al lado del log de apus-guard. Guarda solo lo que no se puede
// volver a leer del repo (la portada y el color que elegiste, cuándo lo
// agregaste); el estado de cada proyecto se lee de git cada vez.

const (
	themeLateral  = "lateral"
	themeCentrado = "centrado"
	themeSelect   = "select"

	fondoFluido = "fluido"
	fondoSolido = "solido"
	fondoOscuro = "oscuro"

	// Más grande que esto, una portada no es una portada.
	maxCoverBytes = 8 << 20
)

// LibraryProject es un proyecto anotado en la biblioteca.
type LibraryProject struct {
	Dir      string `json:"dir"`                // carpeta, absoluta
	Cover    string `json:"cover,omitempty"`    // imagen elegida a mano, absoluta
	Color    string `json:"color,omitempty"`    // color elegido a mano, #rrggbb
	AddedAt  string `json:"addedAt"`            // RFC 3339
	LastSent string `json:"lastSent,omitempty"` // última subida desde apus, RFC 3339
}

// LibraryPrefs es cómo se ve la biblioteca. Es una sola por máquina: el
// estilo es tuyo, no de cada proyecto.
type LibraryPrefs struct {
	Theme      string `json:"theme"`          // lateral, centrado o select
	Fondo      string `json:"fondo"`          // fluido, solido u oscuro
	SinReflejo bool   `json:"sinReflejo"`     // al revés para que el cero sea "con reflejo"
	Home       string `json:"home,omitempty"` // la carpeta de proyectos; vacía es ~/Proyectos
}

type libraryFile struct {
	Version  int               `json:"version"`
	Prefs    LibraryPrefs      `json:"prefs"`
	Projects []*LibraryProject `json:"projects"`
}

// LibraryItem es lo que la página necesita de cada proyecto.
type LibraryItem struct {
	Dir        string `json:"dir"`
	Name       string `json:"name"`
	Exists     bool   `json:"exists"`
	IsRepo     bool   `json:"isRepo"`
	Branch     string `json:"branch"`
	RemoteURL  string `json:"remoteUrl"`
	Browse     string `json:"browse,omitempty"` // la página del repo, si se sabe
	Summary    string `json:"summary"`
	Changes    int    `json:"changes"`
	Ahead      int    `json:"ahead"`
	Secrets    int    `json:"secrets"`              // críticos pendientes en el log de apus-guard
	State      string `json:"state"`                // ok, pend, block, none o missing
	LastCommit string `json:"lastCommit,omitempty"` // RFC 3339
	LastSent   string `json:"lastSent,omitempty"`
	Lang       string `json:"lang,omitempty"`
	Color      string `json:"color"`
	Cover      bool   `json:"cover"`              // hay imagen para /cover
	CoverRev   string `json:"coverRev,omitempty"` // cambia cuando cambia la imagen
}

const (
	stateOK      = "ok"      // al día
	statePending = "pend"    // hay algo para subir
	stateBlocked = "block"   // apus-guard tiene un secreto crítico sin resolver
	stateNoRepo  = "none"    // sin remoto (o ni siquiera es un repo todavía)
	stateMissing = "missing" // la carpeta ya no está
)

func libraryPath() string {
	if p := os.Getenv("APUS_LIBRARY"); p != "" {
		return p
	}
	return filepath.Join(filepath.Dir(ledgerPath()), "library.json")
}

// coversDir guarda las portadas que soltás en la ventana: copias, así la
// imagen original puede moverse o borrarse sin que el proyecto la pierda.
func coversDir() string {
	return filepath.Join(filepath.Dir(libraryPath()), "covers")
}

func defaultPrefs() LibraryPrefs {
	return LibraryPrefs{Theme: themeCentrado, Fondo: fondoFluido}
}

func readLibrary(path string) (*libraryFile, error) {
	lib := &libraryFile{Version: 1, Prefs: defaultPrefs()}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return lib, nil
	}
	if err != nil {
		return nil, err
	}
	// Editado a mano en Windows (PowerShell 5, algún editor), puede traer BOM:
	// sigue siendo el mismo JSON y no tiene que darse por roto.
	data = []byte(strings.TrimPrefix(string(data), "\uFEFF"))
	if len(strings.TrimSpace(string(data))) == 0 {
		return lib, nil
	}
	if err := json.Unmarshal(data, lib); err != nil {
		// Igual que el log: un archivo ilegible no se pisa, se guarda aparte.
		os.Rename(path, path+".roto-"+time.Now().Format("20060102-150405"))
		return &libraryFile{Version: 1, Prefs: defaultPrefs()}, nil
	}
	lib.Prefs = normalPrefs(lib.Prefs)
	return lib, nil
}

func loadLibrary() (*libraryFile, error) {
	return readLibrary(libraryPath())
}

// withLibrary es withLedger para la biblioteca: candado, leer, cambiar,
// escribir a un temporal y renombrar. Si fn devuelve un error, no se escribe.
func withLibrary(fn func(lib *libraryFile) error) error {
	path := libraryPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	unlock, err := lockFile(path + ".lock")
	if err != nil {
		return errors.New("la biblioteca está ocupada por otro proceso")
	}
	defer unlock()

	lib, err := readLibrary(path)
	if err != nil {
		return err
	}
	if err := fn(lib); err != nil {
		return err
	}
	data, err := json.MarshalIndent(lib, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func normalPrefs(p LibraryPrefs) LibraryPrefs {
	switch p.Theme {
	case themeLateral, themeCentrado, themeSelect:
	default:
		p.Theme = themeCentrado
	}
	switch p.Fondo {
	case fondoFluido, fondoSolido, fondoOscuro:
	default:
		p.Fondo = fondoFluido
	}
	return p
}

func (lib *libraryFile) find(dir string) *LibraryProject {
	for _, p := range lib.Projects {
		if samePath(p.Dir, dir) {
			return p
		}
	}
	return nil
}

// cleanDir valida una carpeta que llega de la página: absoluta y existente.
func cleanDir(dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", errors.New("falta la carpeta")
	}
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("la carpeta tiene que ser una ruta completa: %s", dir)
	}
	dir = filepath.Clean(dir)
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		return "", fmt.Errorf("esa carpeta no existe: %s", dir)
	}
	return dir, nil
}

// AddProject anota una carpeta en la biblioteca. Si ya estaba, no la repite.
// Devuelve si era nueva.
func AddProject(dir string) (bool, error) {
	dir, err := cleanDir(dir)
	if err != nil {
		return false, err
	}
	if in := Inspect(dir); in.InsideOf != "" {
		// Lo mismo que Subir: el proyecto es el repo, no una carpeta de adentro.
		dir = filepath.Clean(in.InsideOf)
	}
	added := false
	err = withLibrary(func(lib *libraryFile) error {
		if lib.find(dir) != nil {
			return nil
		}
		lib.Projects = append(lib.Projects, &LibraryProject{Dir: dir, AddedAt: now()})
		added = true
		return nil
	})
	return added, err
}

// RemoveProject saca un proyecto de la biblioteca. No toca la carpeta, y la
// portada copiada se borra solo si era de apus.
func RemoveProject(dir string) error {
	return withLibrary(func(lib *libraryFile) error {
		for i, p := range lib.Projects {
			if samePath(p.Dir, dir) {
				dropOwnCover(p.Cover)
				lib.Projects = append(lib.Projects[:i], lib.Projects[i+1:]...)
				return nil
			}
		}
		return errors.New("ese proyecto no está en la biblioteca")
	})
}

// SetColor fija el color de un proyecto; vacío vuelve al automático.
func SetColor(dir, color string) error {
	color = strings.ToLower(strings.TrimSpace(color))
	if color != "" && !hexColor.MatchString(color) {
		return fmt.Errorf("color inválido: %s (va como #rrggbb)", color)
	}
	return withLibrary(func(lib *libraryFile) error {
		p := lib.find(dir)
		if p == nil {
			return errors.New("ese proyecto no está en la biblioteca")
		}
		p.Color = color
		return nil
	})
}

var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// SetPrefs guarda cómo se ve la biblioteca.
func SetPrefs(p LibraryPrefs) (LibraryPrefs, error) {
	p = normalPrefs(p)
	err := withLibrary(func(lib *libraryFile) error {
		p.Home = lib.Prefs.Home // la carpeta se cambia con SetHome, no con el estilo
		lib.Prefs = p
		return nil
	})
	return p, err
}

// MarkSent anota que el proyecto se subió desde apus. Si no estaba en la
// biblioteca, entra: los proyectos que vas subiendo se juntan solos.
func MarkSent(dir string) error {
	dir = filepath.Clean(dir)
	return withLibrary(func(lib *libraryFile) error {
		p := lib.find(dir)
		if p == nil {
			p = &LibraryProject{Dir: dir, AddedAt: now()}
			lib.Projects = append(lib.Projects, p)
		}
		p.LastSent = now()
		return nil
	})
}

// --- Portadas ----------------------------------------------------------------

var coverExts = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".svg":  "image/svg+xml",
	".ico":  "image/x-icon",
}

// coverCandidates son los lugares donde un proyecto suele tener su imagen, en
// orden de preferencia: una portada explícita antes que un ícono, un ícono
// antes que un logo. %s es el nombre de la carpeta.
var coverCandidates = []string{
	".apus/cover", "cover", ".github/cover", "docs/cover",
	"icon", "assets/icon", "assets/%s", "images/icon", "media/icon", "public/icon",
	"res/icon", "resources/icon", "build/icon", "static/icon",
	"logo", "assets/logo", "images/logo", "media/logo", "public/logo", "docs/logo",
	"extension/images/icon",
	"public/favicon", "static/favicon", "favicon",
}

// Preferencia de formato cuando hay varios con el mismo nombre: los que se ven
// bien grandes primero; el .ico, último (suele traer 16px).
var coverOrder = []string{".png", ".svg", ".webp", ".jpg", ".jpeg", ".gif", ".ico"}

var godotIcon = regexp.MustCompile(`(?m)^config/icon\s*=\s*"res://([^"]+)"`)

var readmeImage = regexp.MustCompile(`!\[[^\]]*\]\(\s*<?([^)\s>]+)>?[^)]*\)|<img[^>]+src\s*=\s*["']([^"']+)["']`)

// findCover busca la imagen de un proyecto dentro de su carpeta. Devuelve ""
// si no hay ninguna que sirva.
func findCover(dir string) string {
	name := strings.ToLower(filepath.Base(dir))
	for _, c := range coverCandidates {
		if strings.Contains(c, "%s") {
			c = fmt.Sprintf(c, name)
		}
		for _, ext := range coverOrder {
			p := filepath.Join(dir, filepath.FromSlash(c+ext))
			if usableCover(p) {
				return p
			}
		}
	}
	// project.godot apunta a su ícono con res://.
	if data, err := os.ReadFile(filepath.Join(dir, "project.godot")); err == nil {
		if m := godotIcon.FindSubmatch(data); m != nil {
			if p, ok := inside(dir, string(m[1])); ok && usableCover(p) {
				return p
			}
		}
	}
	// La primera imagen local del README.
	for _, readme := range []string{"README.md", "readme.md", "README.es.md", "Readme.md"} {
		data, err := os.ReadFile(filepath.Join(dir, readme))
		if err != nil {
			continue
		}
		for _, m := range readmeImage.FindAllSubmatch(data, 20) {
			ref := string(m[1])
			if ref == "" {
				ref = string(m[2])
			}
			if strings.Contains(ref, "://") || strings.HasPrefix(ref, "data:") || strings.HasPrefix(ref, "#") {
				continue // solo lo que está en la carpeta: nada se baja de internet
			}
			ref, _, _ = strings.Cut(ref, "?")
			ref, _, _ = strings.Cut(ref, "#")
			if p, ok := inside(dir, ref); ok && usableCover(p) {
				return p
			}
		}
		break
	}
	return ""
}

// inside une una ruta relativa a dir sin dejar que se escape de dir.
func inside(dir, rel string) (string, bool) {
	rel = strings.TrimPrefix(filepath.FromSlash(rel), "."+string(filepath.Separator))
	// En Windows "\etc\passwd" no es absoluta para IsAbs (le falta la unidad),
	// pero apunta a la raíz del disco: también se rechaza.
	if rel == "" || filepath.IsAbs(rel) || filepath.VolumeName(rel) != "" || os.IsPathSeparator(rel[0]) {
		return "", false
	}
	p := filepath.Join(dir, rel)
	r, err := filepath.Rel(dir, p)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", false
	}
	return p, true
}

func usableCover(p string) bool {
	if _, ok := coverExts[strings.ToLower(filepath.Ext(p))]; !ok {
		return false
	}
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular() && st.Size() > 0 && st.Size() <= maxCoverBytes
}

// coverFor es la imagen que se muestra: la que elegiste, si sigue estando; si
// no, la que tenga el proyecto.
func coverFor(p *LibraryProject) string {
	if p.Cover != "" && usableCover(p.Cover) {
		return p.Cover
	}
	return findCover(p.Dir)
}

// SaveCover guarda una imagen que soltaste sobre un proyecto como su portada.
// Se copia a la carpeta de portadas de apus: nunca se escribe en el proyecto.
func SaveCover(dir string, data []byte, contentType string) error {
	if len(data) == 0 {
		return errors.New("la imagen está vacía")
	}
	if len(data) > maxCoverBytes {
		return fmt.Errorf("la imagen pesa más de %d MB", maxCoverBytes>>20)
	}
	ext := ""
	for e, ct := range coverExts {
		if ct == strings.TrimSpace(strings.ToLower(strings.Split(contentType, ";")[0])) {
			ext = e
			break
		}
	}
	if ext == ".jpeg" {
		ext = ".jpg"
	}
	if ext == "" {
		return errors.New("eso no es una imagen que apus sepa mostrar (png, jpg, gif, webp, svg o ico)")
	}
	if err := os.MkdirAll(coversDir(), 0o700); err != nil {
		return err
	}
	h := fnv.New64a()
	h.Write([]byte(strings.ToLower(filepath.Clean(dir))))
	h.Write(data)
	path := filepath.Join(coversDir(), strconv.FormatUint(h.Sum64(), 36)+ext)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	err := withLibrary(func(lib *libraryFile) error {
		p := lib.find(dir)
		if p == nil {
			return errors.New("ese proyecto no está en la biblioteca")
		}
		if p.Cover != path {
			dropOwnCover(p.Cover)
		}
		p.Cover = path
		return nil
	})
	if err != nil {
		os.Remove(path)
	}
	return err
}

// ResetCover vuelve a la imagen que tenga el proyecto.
func ResetCover(dir string) error {
	return withLibrary(func(lib *libraryFile) error {
		p := lib.find(dir)
		if p == nil {
			return errors.New("ese proyecto no está en la biblioteca")
		}
		dropOwnCover(p.Cover)
		p.Cover = ""
		return nil
	})
}

// dropOwnCover borra una portada solo si es una copia de apus.
func dropOwnCover(path string) {
	if path == "" {
		return
	}
	if rel, err := filepath.Rel(coversDir(), path); err == nil && !strings.HasPrefix(rel, "..") && !strings.ContainsRune(rel, filepath.Separator) {
		os.Remove(path)
	}
}

// --- Estado de cada proyecto ------------------------------------------------

// Library arma la biblioteca para la página: cada proyecto con su estado,
// leído en paralelo. Los críticos pendientes salen del log de apus-guard (no
// se vuelve a escanear: eso queda para cuando subís).
func Library() ([]LibraryItem, LibraryPrefs, error) {
	lib, err := loadLibrary()
	if err != nil {
		return nil, defaultPrefs(), err
	}
	secrets := map[string]int{}
	if l, err := loadLedger(); err == nil {
		for _, e := range l.Entries {
			if e.Status == statusPending && e.Severity == sevCritical {
				secrets[strings.ToLower(filepath.Clean(e.Repo))]++
			}
		}
	}

	items := make([]LibraryItem, len(lib.Projects))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for i, p := range lib.Projects {
		wg.Add(1)
		go func(i int, p *LibraryProject) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			items[i] = describeProject(p, secrets[strings.ToLower(filepath.Clean(p.Dir))])
		}(i, p)
	}
	wg.Wait()
	return items, lib.Prefs, nil
}

func describeProject(p *LibraryProject, secrets int) LibraryItem {
	it := LibraryItem{
		Dir: p.Dir, Name: filepath.Base(p.Dir), LastSent: p.LastSent,
		Color: p.Color, Secrets: secrets, State: stateMissing,
	}
	if it.Color == "" {
		it.Color = autoColor(it.Name)
	}
	if st, err := os.Stat(p.Dir); err != nil || !st.IsDir() {
		return it
	}
	it.Exists = true
	it.Lang = detectLang(p.Dir)
	if c := coverFor(p); c != "" {
		it.Cover = true
		if st, err := os.Stat(c); err == nil {
			it.CoverRev = strconv.FormatInt(st.ModTime().UnixNano()^st.Size(), 36)
		}
	}

	r, last, ok := quickRepo(p.Dir)
	if !ok {
		it.State = stateNoRepo
		it.Summary = "todavía no es un repo"
		return it
	}
	it.IsRepo = true
	it.Summary = r.Summary()
	it.Branch, it.RemoteURL = r.Branch, r.RemoteURL
	it.Changes, it.Ahead = len(r.Files), r.Ahead
	if r.RemoteURL != "" {
		it.Browse = browseURL(r.RemoteURL)
	}
	it.LastCommit = last
	switch {
	case secrets > 0:
		it.State = stateBlocked
	case r.RemoteURL == "":
		it.State = stateNoRepo
	case r.Dirty() || r.Ahead > 0 || (r.HasHead && r.Upstream == ""):
		it.State = statePending
	default:
		it.State = stateOK
	}
	return it
}

// quickRepo es LoadRepo para la biblioteca: la misma foto (rama, upstream,
// commits sin subir, archivos cambiados, remoto) con cuatro procesos de git en
// vez de unos veinte, y tres de ellos en paralelo. En Windows cada git cuesta
// decenas de milisegundos, y la biblioteca lee todos los proyectos de una.
// Devuelve también la fecha del último commit. ok es false si dir no es la
// raíz de un repo con árbol de trabajo.
func quickRepo(dir string) (r *Repo, lastCommit string, ok bool) {
	out, err := git(dir, "rev-parse", "--is-bare-repository", "--show-toplevel")
	lines := strings.Split(out, "\n")
	if err != nil || len(lines) != 2 || lines[0] != "false" || !samePath(filepath.Clean(lines[1]), dir) {
		return nil, "", false
	}
	r = &Repo{Path: filepath.Clean(lines[1]), Name: filepath.Base(dir)}

	var status, remotes, last string
	var statusErr error
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		// --no-optional-locks: leer no debería pelear por index.lock con quien esté trabajando.
		status, statusErr = git(dir, "--no-optional-locks", "status", "--porcelain=v2", "--branch", "-z")
	}()
	go func() { defer wg.Done(); remotes, _ = git(dir, "remote", "-v") }()
	go func() { defer wg.Done(); last, _ = git(dir, "log", "-1", "--format=%cI") }()
	wg.Wait()
	if statusErr != nil {
		return nil, "", false
	}
	parseStatusV2(r, status)
	names, urls := parseRemotes(remotes)
	if r.Remote == "" {
		r.Remote = chooseRemote(names)
	}
	r.RemoteURL = urls[r.Remote]
	if !r.HasHead {
		last = ""
	}
	return r, last, true
}

// parseStatusV2 llena r con la salida de `git status --porcelain=v2 --branch -z`.
func parseStatusV2(r *Repo, out string) {
	upstream, hasAB := "", false
	entries := strings.Split(out, "\x00")
	for i := 0; i < len(entries); i++ {
		e := entries[i]
		switch {
		case strings.HasPrefix(e, "# branch.oid "):
			r.HasHead = strings.TrimPrefix(e, "# branch.oid ") != "(initial)"
		case strings.HasPrefix(e, "# branch.head "):
			if h := strings.TrimPrefix(e, "# branch.head "); h == "(detached)" {
				r.Detached = true
			} else {
				r.Branch = h
			}
		case strings.HasPrefix(e, "# branch.upstream "):
			upstream = strings.TrimPrefix(e, "# branch.upstream ")
		case strings.HasPrefix(e, "# branch.ab "):
			// "+3 -1". Solo aparece si el upstream existe de verdad: uno
			// configurado pero borrado del remoto cuenta como sin upstream,
			// igual que en LoadRepo.
			hasAB = true
			if f := strings.Fields(strings.TrimPrefix(e, "# branch.ab ")); len(f) == 2 {
				r.Ahead, _ = strconv.Atoi(strings.TrimPrefix(f[0], "+"))
			}
		case strings.HasPrefix(e, "# "), e == "":
		default:
			fc, renamed := statusV2Entry(e)
			if renamed && i+1 < len(entries) {
				i++
				fc.Origin = entries[i]
			}
			r.Files = append(r.Files, fc)
		}
	}
	if hasAB {
		r.Upstream = upstream
		r.Remote, _, _ = strings.Cut(upstream, "/")
	}
}

// statusV2Entry lee una entrada de archivo de porcelain v2. renamed es true en
// un rename o copia, donde la ruta vieja viene en la entrada siguiente.
func statusV2Entry(e string) (fc FileChange, renamed bool) {
	xy := func(s string) (string, string) {
		x, y := string(s[0]), string(s[1])
		if x == "." {
			x = " "
		}
		if y == "." {
			y = " "
		}
		return x, y
	}
	// Cuántos campos van antes de la ruta, según el tipo de entrada.
	before := map[byte]int{'1': 8, '2': 9, 'u': 10}
	switch {
	case strings.HasPrefix(e, "? "), strings.HasPrefix(e, "! "):
		return FileChange{Index: e[:1], Work: e[:1], Path: e[2:]}, false
	case len(e) > 4 && before[e[0]] > 0:
		f := strings.SplitN(e, " ", before[e[0]]+1)
		if len(f) == before[e[0]]+1 {
			fc.Index, fc.Work = xy(f[1])
			fc.Path = f[len(f)-1]
		}
		return fc, e[0] == '2'
	}
	return FileChange{Path: e}, false
}

// parseRemotes lee `git remote -v`: los nombres en orden y la URL de cada uno
// (la de fetch, que es la que da `git remote get-url`).
func parseRemotes(out string) (names []string, urls map[string]string) {
	urls = map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		if f := strings.Fields(line); len(f) == 3 && f[2] == "(fetch)" {
			if _, seen := urls[f[0]]; !seen {
				names = append(names, f[0])
				urls[f[0]] = f[1]
			}
		}
	}
	return names, urls
}

// chooseRemote es la regla de defaultRemote sobre una lista ya leída:
// APUS_REMOTE (y nada más, si está puesta), si no origin, si no el único.
func chooseRemote(names []string) string {
	if pref := env("APUS_REMOTE", ""); pref != "" {
		for _, n := range names {
			if n == pref {
				return pref
			}
		}
		return ""
	}
	for _, n := range names {
		if n == "origin" {
			return n
		}
	}
	if len(names) == 1 {
		return names[0]
	}
	return ""
}

// Una paleta de colores apagados, que se leen bien con texto blanco encima.
var autoPalette = []string{
	"#1f6f5c", "#3b4fb8", "#a07a10", "#a2402a", "#6b4a33",
	"#5a2f86", "#2e7a3a", "#34404e", "#8a2f5c", "#1f5f86",
}

func autoColor(name string) string {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(name)))
	return autoPalette[h.Sum32()%uint32(len(autoPalette))]
}

// langMarkers: un archivo en la raíz que delata el lenguaje. Se miran todos y
// quedan hasta dos, en este orden.
var langMarkers = []struct{ file, lang string }{
	{"go.mod", "Go"},
	{"Cargo.toml", "Rust"},
	{"project.godot", "Godot"},
	{"tsconfig.json", "TypeScript"},
	{"package.json", "JavaScript"},
	{"pyproject.toml", "Python"},
	{"requirements.txt", "Python"},
	{"pom.xml", "Java"},
	{"build.gradle", "Java"},
	{"build.gradle.kts", "Kotlin"},
	{"CMakeLists.txt", "C++"},
	{"pubspec.yaml", "Dart"},
	{"composer.json", "PHP"},
	{"Gemfile", "Ruby"},
}

func detectLang(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	have := map[string]bool{}
	csharp := false
	for _, e := range entries {
		n := e.Name()
		have[n] = true
		if ext := strings.ToLower(filepath.Ext(n)); ext == ".csproj" || ext == ".sln" {
			csharp = true
		}
	}
	var langs []string
	seen := map[string]bool{}
	add := func(l string) {
		if !seen[l] && len(langs) < 2 {
			seen[l] = true
			langs = append(langs, l)
		}
	}
	for _, m := range langMarkers {
		if !have[m.file] {
			continue
		}
		if m.lang == "JavaScript" && seen["TypeScript"] {
			continue
		}
		add(m.lang)
	}
	if csharp {
		add("C#")
	}
	if len(langs) == 0 && have["extension"] {
		// El monorepo de apus: Go en la raíz y la extensión en TypeScript.
		if _, err := os.Stat(filepath.Join(dir, "extension", "tsconfig.json")); err == nil {
			add("TypeScript")
		}
	}
	return strings.Join(langs, " + ")
}

var githubOwner = regexp.MustCompile(`github\.com[:/]+([A-Za-z0-9-]{1,39})/`)

// guessLogin adivina tu usuario de GitHub por los remotos de la biblioteca: el
// dueño que más se repite. Sirve para el avatar cuando no hay token guardado.
func guessLogin(items []LibraryItem) string {
	count := map[string]int{}
	for _, it := range items {
		if m := githubOwner.FindStringSubmatch(it.RemoteURL); m != nil {
			count[m[1]]++
		}
	}
	var owners []string
	for o := range count {
		owners = append(owners, o)
	}
	sort.Slice(owners, func(i, j int) bool {
		if count[owners[i]] != count[owners[j]] {
			return count[owners[i]] > count[owners[j]]
		}
		return owners[i] < owners[j]
	})
	if len(owners) == 0 {
		return ""
	}
	return owners[0]
}

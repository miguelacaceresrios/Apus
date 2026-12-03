package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// apus library: la biblioteca desde la terminal. La extensión de VS Code la
// usa para anotar los repos que abrís, sin que tengas que agregarlos a mano.

const libraryUsage = `apus library — los proyectos de la biblioteca

USO
  apus library [--json]          lista los proyectos y su estado
  apus library add CARPETA...    agrega carpetas (las que ya estaban no se repiten)
  apus library remove CARPETA    la saca de la biblioteca; la carpeta no se toca
  apus library scan [CARPETA]    busca repos debajo de CARPETA (o la actual) y los agrega

  -q, --quiet   sin mensajes (para programas)`

func cmdLibrary(args []string) int {
	var (
		asJSON bool
		rest   []string
	)
	for _, a := range args {
		switch a {
		case "--json":
			asJSON = true
		case "-q", "--quiet":
			quiet = true
		case "-h", "--help":
			os.Stdout.WriteString(libraryUsage + "\n")
			return codeOK
		default:
			if strings.HasPrefix(a, "-") {
				return dieMsg(codeUsage, "opción desconocida: "+a, "probá 'apus library --help'")
			}
			rest = append(rest, a)
		}
	}
	if len(rest) == 0 {
		return libraryList(asJSON)
	}

	cmd, dirs := rest[0], rest[1:]
	switch cmd {
	case "list", "ls":
		return libraryList(asJSON)
	case "add":
		if len(dirs) == 0 {
			return dieMsg(codeUsage, "falta la carpeta", "apus library add CARPETA")
		}
		code := codeOK
		for _, d := range dirs {
			abs, _ := filepath.Abs(d)
			added, err := AddProject(abs)
			switch {
			case err != nil:
				warnMsg(err.Error())
				code = codeRepo
			case added:
				okMsg("agregado: " + abs)
			default:
				note("ya estaba: " + abs)
			}
		}
		return code
	case "remove", "rm":
		if len(dirs) != 1 {
			return dieMsg(codeUsage, "remove va con una carpeta", "apus library remove CARPETA")
		}
		abs, _ := filepath.Abs(dirs[0])
		if err := RemoveProject(abs); err != nil {
			return dieMsg(codeRepo, err.Error(), "")
		}
		okMsg("quitado: " + abs)
		return codeOK
	case "scan":
		base := "."
		if len(dirs) > 1 {
			return dieMsg(codeUsage, "scan va con una carpeta como mucho", "")
		}
		if len(dirs) == 1 {
			base = dirs[0]
		}
		abs, _ := filepath.Abs(expandHome(base))
		found, err := ScanForProjects(abs)
		if err != nil {
			return dieMsg(codeRepo, err.Error(), "")
		}
		n := 0
		for _, c := range found {
			if c.InLibrary {
				continue
			}
			if added, err := AddProject(c.Dir); err == nil && added {
				okMsg("agregado: " + c.Dir)
				n++
			}
		}
		note(fmt.Sprintf("%d repos encontrados, %d nuevos en la biblioteca", len(found), n))
		return codeOK
	default:
		return dieMsg(codeUsage, "no conozco 'library "+cmd+"'", "probá 'apus library --help'")
	}
}

func libraryList(asJSON bool) int {
	items, _, err := Library()
	if err != nil {
		return dieMsg(codeRepo, "no pude leer la biblioteca: "+err.Error(), "")
	}
	if asJSON {
		if items == nil {
			items = []LibraryItem{}
		}
		data, _ := json.Marshal(items)
		os.Stdout.Write(append(data, '\n'))
		return codeOK
	}
	if len(items) == 0 {
		note("la biblioteca está vacía: apus library add CARPETA")
		return codeOK
	}
	labels := map[string]string{
		stateOK: "al día", statePending: "cambios", stateBlocked: "BLOQUEADO",
		stateNoRepo: "sin remoto", stateMissing: "no está",
	}
	for _, it := range items {
		fmt.Printf("%-24s %-10s %s\n", it.Name, labels[it.State], it.Dir)
	}
	return codeOK
}

// LibraryCandidate es un repo encontrado al buscar, para elegir cuáles agregar.
type LibraryCandidate struct {
	Dir       string `json:"dir"`
	Name      string `json:"name"`
	RemoteURL string `json:"remoteUrl"`
	Summary   string `json:"summary"`
	Lang      string `json:"lang,omitempty"`
	InLibrary bool   `json:"inLibrary"`
}

// ScanForProjects busca repos debajo de base (hasta tres niveles, sin entrar
// en un repo ni en node_modules y compañía) y dice cuáles ya están.
func ScanForProjects(base string) ([]LibraryCandidate, error) {
	st, err := os.Stat(base)
	if err != nil || !st.IsDir() {
		return nil, fmt.Errorf("esa carpeta no existe: %s", base)
	}
	lib, err := loadLibrary()
	if err != nil {
		return nil, err
	}
	out := []LibraryCandidate{}
	for _, r := range findRepos([]string{base}, 3) {
		out = append(out, LibraryCandidate{
			Dir: r.Path, Name: r.Name, RemoteURL: r.RemoteURL, Summary: r.Summary(),
			Lang: detectLang(r.Path), InLibrary: lib.find(r.Path) != nil,
		})
	}
	return out, nil
}

// defaultScanBase es dónde arranca "Buscar repos": el Escritorio, que es donde
// suelen estar los proyectos; si no hay, la carpeta personal.
func defaultScanBase() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	for _, d := range []string{"Desktop", "Escritorio", filepath.Join("OneDrive", "Desktop"), filepath.Join("OneDrive", "Escritorio")} {
		if st, err := os.Stat(filepath.Join(home, d)); err == nil && st.IsDir() {
			return filepath.Join(home, d)
		}
	}
	return home
}

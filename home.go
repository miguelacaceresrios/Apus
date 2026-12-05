package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// La carpeta de proyectos: donde apus guarda lo que clona y adonde podés
// mudar los proyectos sueltos por el Escritorio. La biblioteca sigue siendo
// el lanzador; esta carpeta es el estante donde viven de verdad.

// defaultHome es ~/Proyectos.
func defaultHome() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Proyectos")
}

// projectsHome es la carpeta elegida en Ajustes, o la de siempre.
func projectsHome(p LibraryPrefs) string {
	if p.Home != "" {
		return p.Home
	}
	return defaultHome()
}

// within dice si dir está dentro de base (o es base).
func within(dir, base string) bool {
	r, err := filepath.Rel(filepath.Clean(base), filepath.Clean(dir))
	if err != nil {
		return false
	}
	if runtime.GOOS == "windows" && !strings.EqualFold(filepath.VolumeName(dir), filepath.VolumeName(base)) {
		return false
	}
	return r == "." || (r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator)))
}

// SetHome cambia la carpeta de proyectos. No mueve nada: lo que ya está en
// la anterior se queda ahí.
func SetHome(dir string) error {
	dir, err := cleanDir(dir)
	if err != nil {
		return err
	}
	return withLibrary(func(lib *libraryFile) error {
		if samePath(dir, defaultHome()) {
			dir = ""
		}
		lib.Prefs.Home = dir
		return nil
	})
}

// MoveToHome muda la carpeta de un proyecto a la carpeta de proyectos y la
// biblioteca y el log de apus-guard la siguen. Es un renombre: nunca copia y
// borra, así que si algo sale mal la carpeta queda donde estaba.
func MoveToHome(dir string) (string, error) {
	var src, target string
	err := withLibrary(func(lib *libraryFile) error {
		p := lib.find(strings.TrimSpace(dir))
		if p == nil {
			return errors.New("ese proyecto no está en la biblioteca")
		}
		src = filepath.Clean(p.Dir)
		home := projectsHome(lib.Prefs)
		if home == "" {
			return errors.New("no sé cuál es tu carpeta de proyectos")
		}
		if st, err := os.Stat(src); err != nil || !st.IsDir() {
			return fmt.Errorf("esa carpeta ya no está: %s", src)
		}
		if within(src, home) {
			return fmt.Errorf("%s ya está en tu carpeta de proyectos", filepath.Base(src))
		}
		if within(home, src) {
			return errors.New("tu carpeta de proyectos está dentro de ese proyecto: no se puede mudar adentro de sí mismo")
		}
		if err := movable(src); err != nil {
			return err
		}
		if err := os.MkdirAll(home, 0o755); err != nil {
			return err
		}
		target = filepath.Join(home, filepath.Base(src))
		if _, err := os.Lstat(target); err == nil {
			return fmt.Errorf("ya hay una carpeta %s en tu carpeta de proyectos", filepath.Base(src))
		}
		if err := os.Rename(src, target); err != nil {
			if !strings.EqualFold(filepath.VolumeName(src), filepath.VolumeName(home)) {
				return fmt.Errorf("%s está en otro disco: apus solo muda carpetas dentro del mismo disco, nunca copia y borra", filepath.Base(src))
			}
			return fmt.Errorf("no pude mudar %s: cerrá lo que la tenga abierta (VS Code, una terminal, el Explorador) y probá de nuevo", filepath.Base(src))
		}
		p.Dir = target
		if p.Cover != "" && within(p.Cover, src) {
			if r, err := filepath.Rel(src, p.Cover); err == nil {
				p.Cover = filepath.Join(target, r)
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	// Los hallazgos de apus-guard están anotados por carpeta: sin esto, un
	// proyecto con un secreto sin resolver aparecería al día.
	if err := withLedger(func(l *ledgerFile) bool {
		changed := false
		for _, e := range l.Entries {
			if samePath(e.Repo, src) {
				e.Repo = target
				changed = true
			}
		}
		return changed
	}); err != nil {
		return target, fmt.Errorf("la mudé a %s, pero no pude actualizar el log de apus-guard: %v", target, err)
	}
	return target, nil
}

// movable frena lo que se rompería al mudarse: una carpeta que es un
// worktree de otro repo, o un repo con worktrees colgando de él.
func movable(dir string) error {
	gitPath := filepath.Join(dir, ".git")
	st, err := os.Lstat(gitPath)
	if err != nil {
		return nil // no es repo: es una carpeta y nada más
	}
	if !st.IsDir() {
		return fmt.Errorf("%s es un worktree o submódulo de otro repo: mudalo con git", filepath.Base(dir))
	}
	if ws, err := os.ReadDir(filepath.Join(gitPath, "worktrees")); err == nil && len(ws) > 0 {
		return fmt.Errorf("%s tiene worktrees de git que se romperían: mudalo con git worktree move", filepath.Base(dir))
	}
	return nil
}

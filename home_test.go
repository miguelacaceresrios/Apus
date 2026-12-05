package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMudarALaCarpetaDeProyectos(t *testing.T) {
	tmp := entorno(t)
	home := filepath.Join(tmp, "Proyectos")
	if err := os.Mkdir(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := SetHome(home); err != nil {
		t.Fatal(err)
	}
	escritorio := filepath.Join(tmp, "Escritorio")
	repo := carpeta(t, escritorio, "cicada", "a.txt")
	sh(t, repo, "git", "init", "-q")
	if _, err := AddProject(repo); err != nil {
		t.Fatal(err)
	}
	if err := withLedger(func(l *ledgerFile) bool {
		l.Entries = append(l.Entries, &Entry{Repo: repo, ID: "x", Status: statusPending, Severity: "critical"})
		return true
	}); err != nil {
		t.Fatal(err)
	}

	target, err := MoveToHome(repo)
	if err != nil {
		t.Fatal(err)
	}
	if !samePath(target, filepath.Join(home, "cicada")) {
		t.Errorf("quedó en %s", target)
	}
	if _, err := os.Stat(filepath.Join(target, "a.txt")); err != nil {
		t.Error("los archivos tienen que mudarse con la carpeta")
	}
	if _, err := os.Stat(repo); !os.IsNotExist(err) {
		t.Error("la carpeta vieja no debería quedar")
	}
	lib, _ := loadLibrary()
	if len(lib.Projects) != 1 || !samePath(lib.Projects[0].Dir, target) {
		t.Errorf("la biblioteca tiene que apuntar a la carpeta nueva: %+v", lib.Projects)
	}
	l, _ := loadLedger()
	if len(l.Entries) != 1 || !samePath(l.Entries[0].Repo, target) {
		t.Errorf("el log de apus-guard tiene que seguir al proyecto: %+v", l.Entries[0])
	}

	if _, err := MoveToHome(target); err == nil {
		t.Error("lo que ya está en la carpeta de proyectos no se muda otra vez")
	}
	if _, err := MoveToHome(filepath.Join(tmp, "otra")); err == nil {
		t.Error("solo se mudan proyectos de la biblioteca")
	}
}

func TestMudarRechaza(t *testing.T) {
	tmp := entorno(t)
	home := filepath.Join(tmp, "Proyectos")
	carpeta(t, home, "apus", "ya.txt")
	if err := SetHome(home); err != nil {
		t.Fatal(err)
	}
	afuera := filepath.Join(tmp, "Escritorio")

	choca := carpeta(t, afuera, "apus", "a.txt")
	worktree := carpeta(t, afuera, "wt", "a.txt")
	escribir(t, filepath.Join(worktree, ".git"), []byte("gitdir: C:/otro/.git/worktrees/wt\n"))
	conWorktrees := carpeta(t, afuera, "padre", "a.txt")
	sh(t, conWorktrees, "git", "init", "-q")
	carpeta(t, filepath.Join(conWorktrees, ".git", "worktrees"), "hijo", "gitdir")
	for _, d := range []string{choca, worktree, conWorktrees} {
		if _, err := AddProject(d); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range []string{choca, worktree, conWorktrees} {
		if _, err := MoveToHome(d); err == nil {
			t.Errorf("%s no debería mudarse", filepath.Base(d))
		}
		if _, err := os.Stat(filepath.Join(d, "a.txt")); err != nil {
			t.Errorf("%s tiene que quedar donde estaba", filepath.Base(d))
		}
	}
	if b, _ := os.ReadFile(filepath.Join(home, "apus", "ya.txt")); b == nil {
		t.Error("la carpeta que ya estaba no se toca")
	}
}

func TestPrefsNoPisaLaCarpeta(t *testing.T) {
	tmp := entorno(t)
	if err := SetHome(tmp); err != nil {
		t.Fatal(err)
	}
	if _, err := SetPrefs(LibraryPrefs{Theme: themeSelect}); err != nil {
		t.Fatal(err)
	}
	lib, _ := loadLibrary()
	if !samePath(lib.Prefs.Home, tmp) || lib.Prefs.Theme != themeSelect {
		t.Errorf("cambiar el estilo no debe cambiar la carpeta: %+v", lib.Prefs)
	}
}

func TestWithin(t *testing.T) {
	base := filepath.Join("C:"+string(filepath.Separator), "p")
	for _, c := range []struct {
		dir  string
		want bool
	}{
		{base, true},
		{filepath.Join(base, "x"), true},
		{filepath.Join(base, "x", "y"), true},
		{base + "2", false},
		{filepath.Join(base, ".."), false},
	} {
		if got := within(c.dir, base); got != c.want {
			t.Errorf("within(%q) = %v", c.dir, got)
		}
	}
}

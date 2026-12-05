package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMatchGitHub(t *testing.T) {
	items := []LibraryItem{
		{Dir: `C:\p\apus`, Name: "apus", State: stateOK, RemoteURL: "https://github.com/Gato/Apus.git"},
		{Dir: `C:\p\cicada`, Name: "cicada", State: statePending, RemoteURL: "git@github.com:gato/cicada.git"},
		{Dir: `C:\p\ajeno`, Name: "ajeno", State: stateOK, RemoteURL: "https://github.com/otra/ajeno"},
		{Dir: `C:\p\suelto`, Name: "suelto", State: stateNoRepo},
	}
	repos := []ghRepoInfo{
		{FullName: "gato/apus", Name: "apus", CloneURL: "https://github.com/gato/apus.git"},
		{FullName: "gato/cicada", Name: "cicada"},
		{FullName: "gato/koishi", Name: "koishi", CloneURL: "https://github.com/gato/koishi.git"},
	}
	rows := MatchGitHub(items, repos)
	got := map[string]MatchRow{}
	for _, r := range rows {
		got[r.Name] = r
	}
	if len(rows) != 5 {
		t.Fatalf("esperaba 5 filas (2 en los dos lados, 1 solo GitHub, 2 solo locales): %+v", rows)
	}
	if r := got["apus"]; r.Repo != "gato/apus" || r.Dir != `C:\p\apus` {
		t.Errorf("apus debería emparejarse aunque cambien las mayúsculas: %+v", r)
	}
	if r := got["cicada"]; r.Repo != "gato/cicada" || r.Dir == "" {
		t.Errorf("cicada debería emparejarse por SSH: %+v", r)
	}
	if r := got["koishi"]; r.Dir != "" || r.CloneURL == "" {
		t.Errorf("koishi es solo de GitHub: %+v", r)
	}
	if r := got["ajeno"]; r.Repo != "" || r.Remote == "" {
		t.Errorf("ajeno apunta a otra cuenta: solo local, con su remoto: %+v", r)
	}
	if r := got["suelto"]; r.Repo != "" || r.Dir == "" {
		t.Errorf("suelto es solo local: %+v", r)
	}
}

func TestMyReposPagina(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		n := 100
		if r.URL.Query().Get("page") == "2" {
			n = 3
		}
		var out []ghRepoInfo
		for i := 0; i < n; i++ {
			out = append(out, ghRepoInfo{FullName: fmt.Sprintf("gato/r%d", i)})
		}
		json.NewEncoder(w).Encode(out)
	}))
	defer srv.Close()
	t.Setenv("APUS_GITHUB_API", srv.URL)

	repos, err := newGitHub("tok").myRepos("")
	if err != nil || len(repos) != 103 {
		t.Fatalf("con token, dos páginas: %d %v", len(repos), err)
	}
	if paths[0] != "/user/repos" {
		t.Errorf("con token van los repos que ve el token: %v", paths)
	}
	paths = nil
	if _, err := newGitHub("").myRepos("gato"); err != nil || paths[0] != "/users/gato/repos" {
		t.Errorf("sin token, los públicos del usuario: %v %v", paths, err)
	}
	if _, err := newGitHub("").myRepos(""); err == nil {
		t.Error("sin token ni usuario no hay de dónde traerlos")
	}
}

func TestCloneRechaza(t *testing.T) {
	base := t.TempDir()
	for _, u := range []string{
		"http://github.com/gato/apus.git",       // sin https
		"https://gitlab.com/gato/apus.git",      // otro sitio
		"https://user:pw@github.com/gato/apus",  // credenciales en la URL
		"https://github.com/gato",               // no es un repo
		"https://github.com/gato/../../windows", // se escaparía de la base
		"file:///C:/Windows",
	} {
		if _, err := CloneRepo(u, base); err == nil {
			t.Errorf("CloneRepo(%q) debería rechazarse", u)
		}
	}
	if err := os.Mkdir(filepath.Join(base, "apus"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := CloneRepo("https://github.com/gato/apus.git", base)
	if err == nil || !strings.Contains(err.Error(), "ya hay una carpeta") {
		t.Errorf("no debería clonar encima de una carpeta que ya existe: %v", err)
	}
}

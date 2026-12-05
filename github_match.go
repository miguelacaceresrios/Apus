package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// La lista Local ↔ GitHub: todos tus repos de GitHub emparejados uno a uno
// con los proyectos de la biblioteca, para ver qué está en los dos lados, qué
// falta clonar y qué nunca se subió.

// ghRepoInfo es lo que la lista necesita de cada repo de GitHub.
type ghRepoInfo struct {
	FullName    string `json:"full_name"`
	Name        string `json:"name"`
	Private     bool   `json:"private"`
	Fork        bool   `json:"fork"`
	Archived    bool   `json:"archived"`
	CloneURL    string `json:"clone_url"`
	HTMLURL     string `json:"html_url"`
	PushedAt    string `json:"pushed_at"`
	Description string `json:"description"`
}

// maxRepoPages corta la paginación: 1000 repos alcanzan para una persona.
const maxRepoPages = 10

// myRepos trae los repos de la cuenta. Con token, los que ve el token
// (también privados y de organizaciones); sin token, los públicos de login.
func (c *ghClient) myRepos(login string) ([]ghRepoInfo, error) {
	var path string
	switch {
	case c.token != "":
		path = "/user/repos?affiliation=owner,collaborator,organization_member&sort=pushed&per_page=100"
	case login != "":
		path = "/users/" + url.PathEscape(login) + "/repos?type=owner&sort=pushed&per_page=100"
	default:
		return nil, errors.New("no sé de qué cuenta traer los repos: guardá un token en Ajustes › Cuenta de GitHub")
	}
	var all []ghRepoInfo
	for page := 1; page <= maxRepoPages; page++ {
		var batch []ghRepoInfo
		if err := c.do("GET", fmt.Sprintf("%s&page=%d", path, page), nil, &batch); err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if len(batch) < 100 {
			break
		}
	}
	return all, nil
}

// MatchRow es una fila de la lista: un repo de GitHub, un proyecto local, o
// los dos cuando son el mismo.
type MatchRow struct {
	Repo        string `json:"repo,omitempty"` // dueño/nombre en GitHub
	RepoURL     string `json:"repoUrl,omitempty"`
	CloneURL    string `json:"cloneUrl,omitempty"`
	Private     bool   `json:"private,omitempty"`
	Fork        bool   `json:"fork,omitempty"`
	Archived    bool   `json:"archived,omitempty"`
	PushedAt    string `json:"pushedAt,omitempty"`
	Description string `json:"description,omitempty"`
	Dir         string `json:"dir,omitempty"` // la carpeta, si está en la biblioteca
	Name        string `json:"name"`
	State       string `json:"state,omitempty"`
	Remote      string `json:"remote,omitempty"` // el remoto local, si no es de esta cuenta
}

// MatchGitHub empareja por dueño/nombre del remoto, sin importar mayúsculas.
// Un proyecto cuyo remoto apunta a un repo que no está en la lista (de otra
// cuenta, o fuera de GitHub) queda como solo local, con su remoto a la vista.
func MatchGitHub(items []LibraryItem, repos []ghRepoInfo) []MatchRow {
	byRepo := map[string]int{}
	for i, it := range items {
		if owner, name, ok := githubRepo(it.RemoteURL); ok {
			byRepo[strings.ToLower(owner+"/"+name)] = i
		}
	}
	used := map[int]bool{}
	var rows []MatchRow
	for _, r := range repos {
		row := MatchRow{Repo: r.FullName, RepoURL: r.HTMLURL, CloneURL: r.CloneURL, Private: r.Private,
			Fork: r.Fork, Archived: r.Archived, PushedAt: r.PushedAt, Description: r.Description, Name: r.Name}
		if i, ok := byRepo[strings.ToLower(r.FullName)]; ok && !used[i] {
			used[i] = true
			row.Dir, row.State, row.Name = items[i].Dir, items[i].State, items[i].Name
		}
		rows = append(rows, row)
	}
	for i, it := range items {
		if used[i] {
			continue
		}
		rows = append(rows, MatchRow{Dir: it.Dir, Name: it.Name, State: it.State, Remote: it.RemoteURL})
	}
	sort.SliceStable(rows, func(a, b int) bool { return strings.ToLower(rows[a].Name) < strings.ToLower(rows[b].Name) })
	return rows
}

// cloneTarget valida la URL (solo https a github.com, dueño/repo) y dice en
// qué carpeta de base quedaría el clon.
func cloneTarget(raw, base string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Hostname(), "github.com") || u.User != nil {
		return "", errors.New("solo se clonan repos de https://github.com")
	}
	owner, name, ok := githubRepo(u.String())
	if !ok || owner == "" || strings.ContainsAny(name, `\/:*?"<>|`) || name == "." || name == ".." {
		return "", errors.New("esa URL no es la de un repo de GitHub")
	}
	if base == "" {
		return "", errors.New("no sé dónde clonarlo")
	}
	return filepath.Join(base, name), nil
}

// CloneRepo clona un repo de GitHub en base y lo agrega a la biblioteca.
// Nunca escribe en una carpeta que ya existe.
func CloneRepo(raw, base string) (string, error) {
	target, err := cloneTarget(raw, base)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(target); err == nil {
		return "", fmt.Errorf("ya hay una carpeta %s: si es ese repo, agregala con Agregar", target)
	}
	if _, err := git(base, "clone", "--quiet", "--", raw, target); err != nil {
		return "", errors.New("git no pudo clonarlo: " + firstLine(err.Error()))
	}
	if _, err := AddProject(target); err != nil {
		return target, err
	}
	return target, nil
}

// apiLibraryGitHub devuelve la lista emparejada.
func (s *uiServer) apiLibraryGitHub(w http.ResponseWriter, r *http.Request) {
	items, _, err := Library()
	if err != nil {
		badRequest(w, "no pude leer la biblioteca: "+err.Error())
		return
	}
	token, _ := loadToken()
	s.mu.Lock()
	login := s.login
	s.mu.Unlock()
	if login == "" {
		login = guessLogin(items)
	}
	source := "público"
	if token != "" {
		source = "token"
	}
	repos, err := newGitHub(token).myRepos(login)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"login": login, "source": source, "base": homeFor(), "rows": MatchGitHub(items, repos),
	})
}

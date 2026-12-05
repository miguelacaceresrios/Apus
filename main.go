package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const version = "2.4.0"

var (
	quiet  bool
	stdin  = bufio.NewReader(os.Stdin)
	colors = wantColors()
)

func wantColors() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return isTerminal(os.Stderr)
}

func paint(code, s string) string {
	if !colors {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func step(s string) {
	if !quiet {
		fmt.Fprintln(os.Stderr, paint("2", "» "+s))
	}
}

func raw(s string) {
	if !quiet && s != "" {
		fmt.Fprintln(os.Stderr, s)
	}
}

func okMsg(s string) {
	if !quiet {
		fmt.Fprintln(os.Stderr, paint("32", "✔")+" "+s)
	}
}

func note(s string) {
	if !quiet && s != "" {
		fmt.Fprintln(os.Stderr, paint("2", "  "+s))
	}
}

func warnMsg(s string) {
	fmt.Fprintln(os.Stderr, paint("33", "!")+" "+s)
}

// dieMsg imprime el error y devuelve el código de salida. En modo ventana no hay
// terminal, así que además lo muestra en un cuadro de diálogo.
func dieMsg(code int, msg, hint string) int {
	if guiMode() {
		text := msg
		if hint != "" {
			text += "\n\n" + hint
		}
		alert("apus", text)
	}
	fmt.Fprintln(os.Stderr, paint("31", "✖")+" "+msg)
	if hint != "" {
		note(hint)
	}
	return code
}

func dieErr(err error) int {
	if f, ok := err.(*Fail); ok {
		return dieMsg(f.Code, f.Msg, f.Hint)
	}
	return dieMsg(codeRepo, err.Error(), "")
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

const usageText = `apus — add + commit + push en un solo vuelo.

USO
  apus [opciones] [mensaje]
  apus ui [--port N] [--dir RUTA]     abre Collocalia, la ventana: biblioteca y Subir
     --quit-on-close                  se apaga al cerrar la ventana (para atajos)
     --dir                            carpeta donde arranca el selector
  apus status [--json] [--dir RUTA]   estado de tus repos
  apus guard [--json] [CARPETA]       busca secretos en lo que se subiría (apus-guard)
  apus guard init [CARPETA]           agrega el chequeo de PR de GitHub Actions al repo
  apus guard --pr                     (en GitHub Actions) revisa el PR y comenta
  apus aerodramus                     abre Aerodramus: los hallazgos de apus-guard
                                      de esta máquina, para revisarlos
  apus library [add|remove|scan]      los proyectos de la biblioteca ('apus library -h')
  apus install                        instala apus para tu usuario: accesos,
                                      menú Inicio y PATH (en Linux, ~/.local/bin)
  apus uninstall                      lo desinstala

OPCIONES
  -m, --message <msg>   Mensaje de commit (igual que el argumento posicional).
  -n, --dry-run         Muestra los comandos sin ejecutar nada.
  -q, --quiet           Silencia la salida de apus.
      --json            Al terminar, una línea JSON en stdout con el desenlace,
                        para programas. Nunca pregunta nada.
  -h, --help            Esta ayuda.
  -V, --version         Versión.

MENSAJE
  Sin mensaje, apus lo genera desde la plantilla por defecto:
      chore: actualización {date}

REMOTO
  apus no crea repos ni configura remotos: eso lo hacés vos, una vez, con
  'git remote add origin <url>'. Si falta, apus te lo dice y no toca nada.
  Lo que sí hace solo es publicar la rama la primera vez ('git push -u').

VARIABLES DE ENTORNO
  APUS_MESSAGE_TEMPLATE   plantilla del mensaje; {date} se reemplaza por la fecha.
  APUS_DATE_FORMAT        formato de fecha estilo date(1) (por defecto '%Y-%m-%d %H:%M').
  APUS_REMOTE             remoto a usar cuando la rama no tiene upstream.
  APUS_DEFAULT_BRANCH     rama inicial al hacer 'git init' (por defecto 'main').
  APUS_REPOS_DIR          carpetas donde buscar repos para 'apus ui' y 'apus status'.
  NO_COLOR                salida sin colores.

CÓDIGOS DE SALIDA
  0  todo bien (incluye "no había nada que hacer")
  1  error de repo (sin remoto, HEAD desprendido, commit rechazado por un hook)
  2  uso incorrecto
  3  el push falló

SALIDA JSON (--json)
  {"apus": "2.4.0", "ok": false, "code": 3, "reason": "offline",
   "summary": "el push falló: main → origin/main", "hint": "…",
   "committed": true, "pushed": false, "commit": "a1b2c3d",
   "branch": "main", "target": "origin/main", "url": "https://github.com/…",
   "steps": [{"cmd": "git add -A"}, …]}
  reason, solo si falla: usage, notRepo, repo, detached, add, commit,
  noRemote, whichRemote, offline, auth, notFound, behind, push.`

func printUsage() {
	os.Stdout.WriteString(usageText + "\n")
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	// aerodramus.exe es el mismo binario con otro nombre: arranca Aerodramus.
	if isAerodramus() {
		return cmdAerodramus(args)
	}
	// apusw.exe con doble clic, sin argumentos: abre la ventana. Si apus no está
	// instalado, antes ofrece instalarlo.
	if guiMode() && len(args) == 0 {
		if offerInstall() {
			return codeOK
		}
		args = []string{"ui"}
	}
	if len(args) > 0 {
		switch args[0] {
		case "ui":
			return cmdUI(args[1:])
		case "status":
			return cmdStatus(args[1:])
		case "guard":
			return cmdGuard(args[1:])
		case "aerodramus":
			return cmdAerodramus(args[1:])
		case "library", "biblioteca":
			return cmdLibrary(args[1:])
		case "install":
			return cmdInstall(args[1:])
		case "uninstall":
			return cmdUninstall(args[1:])
		case "help":
			printUsage()
			return codeOK
		case "version":
			fmt.Printf("apus %s\n", version)
			return codeOK
		}
	}

	var (
		message    string
		messageSet bool
		dryRun     bool
		asJSON     bool
		rest       []string
	)
	// Se mira antes que el resto: con --json, hasta un error de uso sale en JSON.
	for _, a := range args {
		if a == "--" {
			break
		}
		asJSON = asJSON || a == "--json"
	}

	// finish cierra el vuelo: el resumen en stderr y, con --json, la línea en stdout.
	finish := func(res *Result, err error) int {
		code := codeOK
		if err != nil {
			code = dieErr(err)
		} else {
			okMsg(res.Summary)
			note(res.URL)
		}
		if asJSON {
			printFlight(res, err, code)
		}
		return code
	}
	usage := func(msg, hint string) int {
		return finish(nil, fail(codeUsage, "%s", msg).withHint(hint).withReason(reasonUsage))
	}

	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			rest = append(rest, args[i+1:]...)
			break
		}
		if len(a) > 1 && strings.HasPrefix(a, "-") {
			switch {
			case a == "-m" || a == "--message":
				if i+1 >= len(args) {
					return usage("-m necesita un mensaje", "")
				}
				i++
				message, messageSet = args[i], true
			case strings.HasPrefix(a, "--message="):
				message, messageSet = strings.TrimPrefix(a, "--message="), true
			case a == "-n" || a == "--dry-run":
				dryRun = true
			case a == "-q" || a == "--quiet":
				quiet = true
			case a == "--json":
				// ya visto
			case a == "-h" || a == "--help":
				printUsage()
				return codeOK
			case a == "-V" || a == "--version":
				fmt.Printf("apus %s\n", version)
				return codeOK
			default:
				return usage("opción desconocida: "+a, "probá 'apus --help'")
			}
			continue
		}
		rest = append(rest, args[i:]...)
		break
	}

	if len(rest) > 0 {
		if messageSet {
			return usage("mensaje duplicado: usá -m o el argumento posicional, no ambos", "")
		}
		message, messageSet = rest[0], true
		if len(rest) > 1 {
			return usage("demasiados argumentos: '"+rest[1]+"'", "¿le faltan comillas al mensaje?")
		}
	}

	cwd, err := os.Getwd()
	if err != nil {
		return finish(nil, fail(codeRepo, "no pude leer el directorio actual: %s", err).withReason(reasonRepo))
	}

	// ¿Es un repo? Si no, ofrecemos iniciarlo.
	if !gitOK(cwd, "rev-parse", "--is-inside-work-tree") {
		if asJSON || !canPrompt() {
			return finish(nil, fail(codeRepo, "esto no es un repositorio git: %s", cwd).withReason(reasonNotRepo))
		}
		warnMsg("esto no es un repositorio git: " + cwd)
		yes, err := confirm("¿lo inicializo acá?", true)
		if err != nil || !yes {
			return finish(nil, fail(codeRepo, "listo, no toco nada").withReason(reasonNotRepo))
		}
		branch := env("APUS_DEFAULT_BRANCH", "main")
		step("git init -b " + branch)
		if dryRun {
			return finish(&Result{Summary: "dry-run: todo lo demás depende de ese init"}, nil)
		}
		if out, err := gitCombined(cwd, "init", "-b", branch); err != nil {
			if out2, err2 := gitCombined(cwd, "init"); err2 != nil {
				return finish(nil, fail(codeRepo, "no se pudo inicializar el repo: %s", firstLine(out+out2)).withReason(reasonRepo))
			}
		}
	}

	repo, err := LoadRepo(cwd)
	if err != nil {
		return finish(nil, fail(codeRepo, "%s", err).withReason(reasonRepo))
	}

	flow := &Flow{
		DryRun: dryRun,
		Say: func(kind, text string) {
			switch kind {
			case "cmd":
				step(text)
			case "out":
				raw(text)
			case "warn":
				warnMsg(text)
			}
		},
	}

	res, err := flow.Push(repo, message)
	if err == nil && res != nil && res.Pushed && !dryRun {
		// Lo que subís queda en la biblioteca, también desde la terminal y desde la
		// extensión. Si no se puede anotar, la subida ya salió bien igual.
		MarkSent(repo.Path)
	}
	return finish(res, err)
}

// flightJSON es la línea que imprime `apus --json` al terminar. Los campos se
// pueden agregar, pero no cambiar: hay programas que la leen.
type flightJSON struct {
	Apus      string `json:"apus"`
	OK        bool   `json:"ok"`
	Code      int    `json:"code"`
	Reason    string `json:"reason,omitempty"`
	Summary   string `json:"summary"`
	Hint      string `json:"hint,omitempty"`
	Committed bool   `json:"committed"`
	Pushed    bool   `json:"pushed"`
	Commit    string `json:"commit,omitempty"`
	Branch    string `json:"branch,omitempty"`
	Target    string `json:"target,omitempty"`
	URL       string `json:"url,omitempty"`
	Steps     []Step `json:"steps"`
}

func printFlight(res *Result, err error, code int) {
	out := flightJSON{Apus: version, OK: err == nil, Code: code, Steps: []Step{}}
	if res != nil {
		out.Summary = res.Summary
		out.Committed = res.Committed
		out.Pushed = res.Pushed
		out.Commit = res.Commit
		out.Branch = res.Branch
		out.Target = res.Target
		out.URL = res.URL
		if res.Steps != nil {
			out.Steps = res.Steps
		}
	}
	if err != nil {
		out.Summary = err.Error()
		out.Reason = reasonRepo
		if f, ok := err.(*Fail); ok {
			out.Hint = f.Hint
			if f.Reason != "" {
				out.Reason = f.Reason
			}
		}
	}
	// Sin escapar <, > y &: la pista "git remote add origin <url>" se lee tal cual.
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(out)
}

// confirm hace una pregunta de sí/no en la terminal.
func confirm(question string, def bool) (bool, error) {
	hint := "s/n"
	if def {
		hint = "S/n"
	} else {
		hint = "s/N"
	}
	line, err := ask(fmt.Sprintf("%s (%s)", question, hint), "")
	if err != nil {
		return false, err
	}
	line = strings.ToLower(strings.TrimSpace(line))
	if line == "" {
		return def, nil
	}
	return strings.HasPrefix(line, "s") || strings.HasPrefix(line, "y"), nil
}

// ask escribe la pregunta en stderr y lee una línea de stdin.
func ask(question, def string) (string, error) {
	prompt := paint("1", "?") + " " + question
	if def != "" {
		prompt += " " + paint("2", "["+def+"]")
	}
	fmt.Fprint(os.Stderr, prompt+": ")
	line, err := stdin.ReadString('\n')
	if err != nil && line == "" {
		fmt.Fprintln(os.Stderr)
		return "", fail(codeRepo, "no hay nadie del otro lado para responder")
	}
	line = strings.TrimRight(line, "\r\n")
	if strings.TrimSpace(line) == "" {
		return def, nil
	}
	return line, nil
}

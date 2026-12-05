<p align="center">
  <img src="assets/apus.png" width="96" alt="apus">
</p>

<h1 align="center">apus</h1>

<p align="center">Tu carpeta a GitHub, en un paso.<br>Elegís una carpeta, pegás la URL del repo, y se sube todo.</p>

---

*Apus* es el género del vencejo, el ave de vuelo nivelado más rápida que existe. La herramienta hace lo mismo con tus cambios: `git init` si hace falta, `add`, `commit` y `push`, en un paso, para volver a trabajar.

Corre en Windows, Linux y macOS. Es un solo binario, sin dependencias más allá de `git`.

**Collocalia** es la ventana de apus: tus proyectos como portadas, para abrirlos, ordenarlos y subirlos. Se llama como el género de las salanganas que anidan en colonia, del latín *collocare*, "acomodar en su lugar". El comando de la terminal sigue siendo `apus`.

La extensión de VS Code, [**Apus affinis**](https://github.com/miguelacaceresrios/apus-affinis), vive en su propio repo. Usa el apus que tengas instalado: le pide `apus --json` para subir sola cuando dejás de tocar el repo y, desde la 2.4, `apus library add` para que los repos que abrís aparezcan en la biblioteca. Cada uno tiene sus versiones; lo que los une es ese contrato.

## Collocalia, la ventana

Collocalia abre en la [biblioteca](#la-biblioteca). Esta otra página, la de **Subir**, aparece cuando hace falta algo que solo se hace acá: conectar a GitHub un proyecto sin remoto, juntar los cambios que GitHub tiene y tu carpeta no, o ver qué encontró apus-guard. Después de una subida limpia vuelve sola a la biblioteca; **← Biblioteca** o `Esc` también vuelven.

<p align="center">
  <img src="docs/ventana.png" width="420" alt="Ventana de apus: carpeta, URL del repo y botón Subir">
</p>

1. **Carpeta**: la escribís o tocás **Elegir…** para abrir el selector del sistema.
2. **URL del repo**: la pegás. Si la carpeta ya tenía remoto, aparece sola.
3. **Subir**.

Por detrás, apus inicializa el repo si la carpeta no lo era, pone esa URL como `origin`, hace `add -A`, un commit con mensaje automático y el push.

Tiene estos cuidados:

- Antes de tocar nada pasa **apus-guard**, que busca secretos en lo que se va a subir (ver abajo). Si encuentra uno crítico, no sube nada.
- Si GitHub rechaza el push porque tiene commits que tu carpeta no tiene (por ejemplo, creaste el repo con README), no te deja con el error de git:
  - trae lo del remoto y ensaya el merge sin tocar tu carpeta;
  - si no choca nada, te ofrece **Traer y continuar**, y sube;
  - si hay archivos que cambiaron en los dos lados, te los muestra y te deja elegir: **Traer cambios remotos (rebase)**, para resolver los choques en tu editor y tocar **Continuar**, o **Sobrescribir remoto (force push)**, con una advertencia aparte. Nunca es lo que pasa por defecto, y solo pisa lo que viste: si GitHub cambió mientras decidías, no pisa nada;
  - si quedaste a mitad de resolver, al volver a abrir la carpeta te muestra qué falta, con **Continuar** y **Cancelar y dejar todo como estaba**.
- Si la carpeta apuntaba a otro remoto y pegás una URL distinta, te avisa antes de subir.
- Si elegís una subcarpeta de otro repo, no sube el repo de afuera.
- Recuerda la última carpeta.
- Se cierra sola cuando cerrás la ventana.

En Windows la ventana es nativa ([Wails](https://wails.io) sobre WebView2, que viene con Windows 10 y 11): no depende del navegador, no abre terminal (`apusw.exe`, ni la suya ni la de cada `git`) y, si ya está abierta, abrir apus de nuevo la trae al frente. Los enlaces a GitHub se abren en tu navegador. Con `APUS_BROWSER=1` vuelve a abrirse en el navegador, como en Linux y macOS. Si algo falla antes de abrir, muestra el error en un cuadro de diálogo. La ventana sigue el tema claro u oscuro del sistema.

## La biblioteca

Tus proyectos como portadas, para subir cualquiera sin volver a elegir la carpeta. Es lo primero que muestra la ventana.

- **Qué entra:** lo que agregás con **Agregar** (`A`), los repos que encuentra **Buscar repos** (`B`: elegís una carpeta, por defecto el Escritorio, y marcás cuáles), todo lo que subís con apus (la ventana, la terminal o la extensión) y, con la extensión de VS Code, los repos que abrís. Quitar un proyecto no toca su carpeta.
- **La portada** sale del propio proyecto, sin bajar nada de internet: `.apus/cover.*`, `cover.*`, `icon.*`, `assets/icon.*`, `logo.*` y parecidos, el ícono de `project.godot`, o la primera imagen local del README. Si no tiene, va su color. Para elegir otra, soltá una imagen sobre la portada: apus guarda una copia aparte y nunca escribe en el proyecto.
- **El estado** se lee de git cada vez: al día, cambios sin subir, sin remoto, o bloqueado si apus-guard tiene un secreto crítico pendiente en el log.
- **Subir** (`Enter`) es el mismo vuelo de la ventana, al remoto que ya tiene el proyecto. Si no tiene remoto, si GitHub tiene cambios que el proyecto no tiene, o si apus-guard encuentra un secreto, te lleva a la página de Subir con la carpeta puesta y te dice por qué. `C` lo abre en VS Code, `L` muestra lo que corrió git.
- **Tres estilos**, en **Ajustes** (`,`): *Vitrina*, las portadas en fila, como cajas en un estante; *Escenario*, una al frente con su reflejo, y fondo fluido, sólido u oscuro; *Arcade*, una pantalla de selección con kanji y caja de diálogo. Lo que elegís queda guardado.
- **Tus repos de GitHub** (`G`): cada repo de tu cuenta al lado de su carpeta. Lo que está solo en GitHub se clona con un clic; lo que está solo en tu máquina se conecta. Sin token, solo se ven los repos públicos.
- **Carpeta de proyectos** (`~/Proyectos`, se cambia en Ajustes): ahí clona apus, y ahí podés mudar los proyectos sueltos por el Escritorio con *Ajustes › Ordenar* o *Editar › Mudar*. La biblioteca y apus-guard siguen a la carpeta.
- **Buscador rápido** (`Ctrl+K` o `/`): unas letras del nombre y `Enter` te lleva a ese proyecto.
- El avatar es la imagen pública de tu perfil de GitHub: el usuario del token guardado, o si no hay, el dueño que más se repite en los remotos.

Se guarda en `library.json`, al lado del log de apus-guard, con las portadas elegidas en `covers/`. `APUS_LIBRARY` cambia dónde.

Desde la terminal: `apus library` la lista (`--json` para programas), `apus library add CARPETA…` agrega, `apus library remove CARPETA` quita y `apus library scan [CARPETA]` busca repos y agrega los nuevos.

## apus-guard

Revisa lo que "Subir" va a mandar: los archivos nuevos y los que cambiaron desde el último push, sin los que ignora `.gitignore`. Las reglas son fijas y apuntan a .NET y Azure:

| Qué busca | Dónde | Severidad |
|---|---|---|
| `Password=` / `Pwd=` en un connection string de SQL Server | `appsettings*.json` | crítico |
| `User ID=` en un connection string sin contraseña a la vista | `appsettings*.json` | aviso |
| `AccountKey=` (Azure Storage), `SharedAccessKey=` (Service Bus, Event Hubs) | appsettings, `.cs`, `.config`, `.yml`, `.env` y otros de texto | crítico |
| Claves con nombre de secreto (`ApiKey`, `ClientSecret`, `Secret`, `Token`, `Password`) con un valor escrito | `appsettings*.json` | crítico |
| `ClientId` con un valor escrito | `appsettings*.json` | aviso |
| Connection strings de SQL Server armados en el código | `.cs` | crítico con contraseña, si no aviso |

- **Cada hallazgo muestra** el archivo, la línea, la severidad, el valor tapado (un prefijo corto y `****`, nunca el secreto entero) y qué hacer: `dotnet user-secrets` con la clave exacta, la variable de entorno equivalente, Azure Key Vault o Managed Identity, según el caso.
- **No marca relleno:** valores vacíos, `CHANGE_ME`, `<password>`, `${DB_PASSWORD}`, `#{Token}#`, referencias de Key Vault (`@Microsoft.KeyVault(...)`), la clave pública del emulador de Storage, ni connection strings con `Integrated Security` o Managed Identity.
- **Para ignorar una línea** que no es un secreto, agregale el comentario `apus-guard:ignore`, o marcala como ignorada en [Aerodramus](#aerodramus).
- Los **avisos** se muestran, pero no frenan la subida.

Desde la terminal: `apus guard` revisa la carpeta actual, y `apus guard --json` devuelve los hallazgos en JSON.

**Issues en GitHub.** En la biblioteca, **Ajustes › Cuenta de GitHub**, guardá un token con permiso de *Issues* (lectura y escritura). Cuando apus-guard frena una subida a un repo de GitHub, abre un issue por cada hallazgo crítico: archivo, línea, severidad, la línea tapada y qué hacer. Antes de abrirlo se fija si ya hay uno abierto para ese archivo, línea y regla, así no se repite. El token va al llavero del sistema (el Administrador de credenciales en Windows, el Llavero en macOS, Secret Service en Linux): nunca a un archivo, y nunca aparece en la ventana ni en un log.

**Chequeo en los pull requests.** En **GitHub → Agregar a este repo** (o `apus guard init`), apus deja `.github/workflows/apus-guard.yml` en la carpeta. En cada PR baja la misma versión de apus, verifica su SHA-256 y corre las mismas reglas sobre las líneas que agrega el PR. Comenta cada hallazgo en su línea, como comentario de revisión, y falla el check si hay algo crítico. Para que eso bloquee el merge, pedí el check `apus-guard / guard` en la protección de la rama.

## Aerodramus

Cada vez que apus-guard revisa una carpeta, anota lo que encontró en un log de esta máquina, fuera de los repos: `%LOCALAPPDATA%\apus\guard-log.json` en Windows, `~/.local/state/apus/guard-log.json` en Linux y `~/Library/Application Support/apus/guard-log.json` en macOS. Como la ventana, guarda el valor tapado, nunca el secreto.

**Aerodramus** es la ventana para revisar ese log: los hallazgos de todos tus repos, agrupados por repo, con su severidad y su estado (pendiente, resuelto o ignorado). Por cada uno podés abrir el archivo en la línea exacta (en VS Code, si está instalado), copiar el arreglo, marcarlo resuelto o ignorarlo. Lo ignorado deja de frenar la subida, y lo que sacás del código se da por resuelto la próxima vez que apus-guard revisa ese archivo.

Se abre desde el menú Inicio (o el de aplicaciones en Linux) o con `apus aerodramus`. No frena nada ni se conecta a ningún lado: solo lee y escribe el log.

## La terminal

Dentro de un repo que ya tiene remoto:

```bash
apus                        # add + commit (mensaje automático) + push
apus "fix: arreglo bug X"   # con mensaje propio
apus -n                     # muestra lo que haría, sin hacerlo
apus status                 # estado de los repos de la carpeta actual
apus ui                     # abre la ventana
apus guard                  # busca secretos en lo que se subiría (apus-guard)
apus aerodramus             # abre Aerodramus, para revisar lo que encontró apus-guard
apus install                # instala apus para tu usuario (y apus uninstall lo saca)
```

| Opción | Qué hace |
|---|---|
| `-m, --message <msg>` | Mensaje de commit (igual que el argumento posicional). |
| `-n, --dry-run` | Muestra los comandos sin ejecutar nada. |
| `-q, --quiet` | Silencia la salida. |
| `--json` | Al terminar, una línea JSON en stdout con el desenlace. Para programas: nunca pregunta nada. |
| `-h, --help` | Ayuda. |
| `-V, --version` | Versión. |

Si la carpeta no es un repo, ofrece iniciarla. Si la rama nunca se publicó, hace `git push -u`. Para la terminal, el remoto lo ponés vos una vez con `git remote add origin <url>`.

## Instalación

### Windows

Bajá [`apusw.exe`](https://github.com/miguelacaceresrios/collocalia/releases/latest/download/apusw.exe) y abrilo. Te pregunta si querés instalarlo. Decí que sí y listo:

- Collocalia queda en el menú Inicio y en el escritorio, con su ícono;
- `apus` funciona en cualquier terminal nueva;
- se desinstala desde *Configuración → Aplicaciones instaladas*, como cualquier programa.

No pide permisos de administrador: todo queda en tu usuario, en `%LOCALAPPDATA%\Programs\apus`. Cuando bajes una versión nueva y la abras, te ofrece actualizar la instalada.

Los binarios no están firmados, así que la primera vez SmartScreen puede frenarlo: *Más información → Ejecutar de todos modos*.

Si preferís la terminal, esto hace lo mismo sin pasar por SmartScreen:

```powershell
irm https://raw.githubusercontent.com/miguelacaceresrios/collocalia/master/scripts/install.ps1 | iex
```

### Linux y macOS

```bash
curl -fsSL https://raw.githubusercontent.com/miguelacaceresrios/collocalia/master/scripts/install.sh | sh
```

Queda en `~/.local/bin/apus` y, en Linux, en el menú de aplicaciones con su ícono. Para sacarlo: `apus uninstall`.

El selector de carpetas usa `zenity` o `kdialog` en Linux, y el nativo en Windows y macOS.

### A mano

Cada versión trae los binarios en [Releases](https://github.com/miguelacaceresrios/collocalia/releases/latest), para Windows (x64 y ARM), Linux y macOS (Intel y Apple Silicon). Cualquiera se instala solo con `apus install`, y cada release trae `SHA256SUMS.txt` para verificar la descarga (`Get-FileHash` en Windows, `sha256sum` en Linux y macOS).

### Compilar

Hace falta [Go 1.26](https://go.dev/dl/).

```powershell
git clone https://github.com/miguelacaceresrios/collocalia
cd collocalia
.\scripts\build.ps1 -Install    # compila e instala esta versión
```

En Linux y macOS: `make build && dist/apus install`.

**Solo la versión en Bash**

[`scripts/apus.sh`](scripts/apus.sh) es la versión original: la misma lógica de terminal en un solo archivo, sin ventana.

```bash
curl -o ~/.local/bin/apus https://raw.githubusercontent.com/miguelacaceresrios/collocalia/master/scripts/apus.sh
chmod +x ~/.local/bin/apus
```

## Configuración

Variables de entorno, todas opcionales:

| Variable | Por defecto | Qué hace |
|---|---|---|
| `APUS_MESSAGE_TEMPLATE` | `chore: actualización {date}` | Plantilla del mensaje; `{date}` es la fecha y hora. |
| `APUS_DATE_FORMAT` | `%Y-%m-%d %H:%M` | Formato de la fecha, al estilo de `date`. |
| `APUS_DEFAULT_BRANCH` | `main` | Rama inicial cuando apus hace `git init`. |
| `APUS_REMOTE` | — | Remoto a usar si hay varios y ninguno se llama `origin`. |
| `APUS_REPOS_DIR` | carpeta actual | Dónde busca repos `apus status`, y dónde arranca el selector. |
| `NO_COLOR` | — | Salida sin colores. |

## Códigos de salida

| Código | Significado |
|---|---|
| `0` | Todo bien, incluido "no había nada que hacer". |
| `1` | Problema con el repo: sin remoto, HEAD desprendido, commit rechazado por un hook. |
| `2` | Uso incorrecto. |
| `3` | Falló el push. El commit ya quedó hecho: corregí y volvé a correr. |

`apus status --json` devuelve el formato de un módulo `custom` de Waybar.

## Salida JSON

Con `--json`, apus escribe los pasos en stderr como siempre y, al terminar, **una sola línea** en stdout, salga bien o mal:

```json
{"apus":"2.5.0","ok":false,"code":3,"reason":"offline",
 "summary":"el push falló: main → origin/main",
 "hint":"sin conexión con el remoto: el commit quedó guardado, volvé a correr apus cuando haya conexión",
 "committed":true,"pushed":false,"commit":"a1b2c3d",
 "branch":"main","target":"origin/main","steps":[{"cmd":"git add -A"},{"cmd":"git commit -m …","out":"…"}]}
```

| Campo | Qué es |
|---|---|
| `ok`, `code` | Si salió bien, y el código de salida. |
| `reason` | Solo si falló: `usage`, `notRepo`, `repo`, `detached`, `add`, `commit`, `noRemote`, `whichRemote`, `offline`, `auth`, `notFound`, `behind` o `push`. |
| `summary`, `hint` | Lo mismo que se ve en la terminal, en castellano. Para mostrar, no para comparar: para eso está `reason`. |
| `committed`, `pushed`, `commit` | Si hizo el commit (y cuál) y si subió. Con el código `3` el commit ya quedó hecho. |
| `branch`, `target`, `url` | La rama, a dónde subió, y la página del repo, sin usuario ni token. |
| `steps` | Cada comando de git que corrió, con lo que dijo. |

Los campos se pueden agregar en versiones nuevas, pero no cambiar. Solo el binario tiene `--json`; `apus.sh` no.

## Seguridad

En Windows, la ventana nativa le habla a apus adentro del mismo proceso: no hay ningún puerto abierto. Igual exige una cabecera propia y rechaza todo pedido que venga de otro origen. En Linux y macOS (y con `--no-open` o `APUS_BROWSER=1`) la ventana es una página servida por el mismo binario en `127.0.0.1`. Cada vez que arranca genera un token. Solo atiende pedidos que traigan ese token, una cabecera propia y el `Host` exacto. Así, ninguna otra página del navegador, ni un dominio que resuelva a `127.0.0.1`, puede subir nada.

## Desarrollo

```
apus/
├── *.go                  núcleo, terminal, ventana, apus-guard, Aerodramus, GitHub e instalador
├── rsrc_windows_*.syso   ícono y versión de los .exe (los genera make icons)
├── ui/index.html         la ventana
├── ui/aerodramus.html    Aerodramus
├── assets/               el logo (apus.svg) y los íconos que salen de él
├── docs/                 imágenes del README
├── scripts/
│   ├── install.ps1       instalador de una línea para Windows
│   ├── install.sh        instalador de una línea para Linux y macOS
│   ├── build.ps1         compilación en Windows
│   ├── apus.sh           versión en Bash
│   └── test.sh           pruebas de la terminal
├── tools/icongen/        dibuja los íconos desde apus.svg
├── Makefile
└── CHANGELOG.md
```

**Pruebas**

```bash
make test                    # todo: vet, go test y las dos baterías de la terminal
```

En Windows, `.\scripts\build.ps1 -Test`.

- `go test` cubre la ventana (carpeta nueva, repo al día, cambio de URL, carpeta vacía, subcarpeta de otro repo, entradas inválidas), el push rechazado (traer y continuar, rebase con conflictos, continuar, cancelar, sobrescribir), apus-guard (cada regla, el relleno que no cuenta, que el secreto no se filtre), GitHub contra una API simulada (issues sin duplicar, comentarios de revisión, el workflow), el llavero de Windows, la detección del binario de ventana y la copia que usa el instalador.
- `scripts/test.sh` son 31 casos de la terminal, que corren contra `apus.sh` y contra el binario (`APUS_IMPL=go`).

Todo corre en carpetas temporales, con un repo local haciendo de GitHub, y sin tocar tu configuración de git. CI corre lo mismo en Linux y Windows.

**Íconos**: el logo es `assets/apus.svg`. `make icons` (o `go run ./tools/icongen`) lo dibuja sobre el cuadrado crema y deja `apus.ico` y `apus.png` (y los de Aerodramus, en tonos oscuros), y vuelve a generar los `.syso` con el ícono de los `.exe`. La ventana usa `apus.png`, que va adentro del binario.

Los cambios de cada versión están en [CHANGELOG.md](CHANGELOG.md).

## Licencia

[MIT](LICENSE)

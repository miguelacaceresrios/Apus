# Cambios

## 2.5.0 - 2026-12-05

- **La ventana se llama Collocalia.** Es el género de las salanganas que anidan en colonia, del latín *collocare*, "acomodar en su lugar": la biblioteca donde viven tus proyectos. El comando sigue siendo `apus`, y la extensión no cambia. Al instalar, el acceso **apus** del menú Inicio y del escritorio pasa a ser **Collocalia** (`collocalia.exe`, el mismo binario); `apusw.exe` sigue estando, para quien ya lo usa. Tiene ícono propio: tres vencejos en bandada, crema sobre el azul verdoso de la salangana (en los tamaños chicos, uno solo).
- **Tus repos de GitHub** (*Agregar › Tus repos de GitHub…* o `G`): todos los repos de tu cuenta emparejados uno a uno con tus carpetas. Se ve qué está en los dos lados, qué está solo en GitHub (con **Clonar**, que lo clona en tu carpeta de proyectos y lo suma a la biblioteca) y qué está solo en tu máquina (con **Conectar**). Con el token de Ajustes entran también los privados y los de tus organizaciones.
- **Carpeta de proyectos** (*Ajustes › Carpeta de proyectos*, `~/Proyectos` si no elegís otra): ahí clona apus, y desde ahí podés **Ordenar** el Escritorio, eligiendo qué proyectos mudar, o mudar uno solo desde *Editar*. La biblioteca y el log de apus-guard siguen a la carpeta. Es un renombre dentro del mismo disco, nunca copiar y borrar; no muda worktrees de git ni pisa una carpeta que ya exista.
- **Buscador rápido** (`Ctrl+K` o `/`): escribís unas letras y saltás a ese proyecto, aunque haya un filtro puesto.
- **Ventana nativa en Windows** ([Wails](https://wails.io) sobre WebView2): sin consola, sin depender de Edge y sin puerto abierto, porque la ventana le habla a apus adentro del proceso. Abrir apus de nuevo trae al frente la ventana que ya está, y los enlaces a GitHub se abren en el navegador. Vale también para Aerodramus. En Linux y macOS sigue la ventana del navegador; `APUS_BROWSER=1` la usa también en Windows. Compilar apus pide Go 1.26.
- La extensión de VS Code vuelve a su propio repo, [apus-affinis](https://github.com/miguelacaceresrios/apus-affinis). Se relacionan por `apus --json` y `apus library add`.
- **La ventana abre en la biblioteca.** La página de Subir aparece solo cuando hace falta: un proyecto sin remoto, un push que GitHub rechaza porque tiene cambios que el proyecto no, o un secreto que encontró apus-guard. Llega con la carpeta puesta y dice por qué; después de una subida limpia vuelve sola. El token de GitHub está en **Ajustes › Cuenta de GitHub**.
- **La biblioteca carga mucho más rápido**: con 23 proyectos, de 7 a 9 segundos a 1. Lee cada proyecto con 4 procesos de git en vez de unos 20, y al volver a abrirla muestra al instante lo último que vio mientras lee lo nuevo.
- **Los estilos tienen nombre propio** y viven en Ajustes, con una miniatura de cada uno: *Vitrina* (antes Lateral), *Escenario* (Centrado) y *Arcade* (Select). Ya no están en la barra de arriba.
- **Arriba, Agregar y Ajustes.** *Agregar* junta las dos formas de sumar proyectos (una carpeta, o buscar repos en una carpeta); *Ajustes* queda para toda la biblioteca (fondo, reflejo, cuenta de GitHub). Lo de un proyecto (color, portada, quitarlo) está en su botón **Editar** (`P`).
- **Barra de acciones** en lugar de la lista de atajos: botones para el proyecto elegido, y el principal dice lo que va a pasar (*Subir 3 cambios y 1 commit*, *Conectar a GitHub*, *Ver lo que encontró apus-guard*, *Al día*). Al lado, VS Code, Carpeta, GitHub y Log; los atajos quedan como pista.
- **Sin parpadeos al refrescar**: la biblioteca ya no rehace todas las portadas cada vez que lee los proyectos; solo cambia las que cambiaron. Al volver a la ventana relee si pasó medio minuto, no cada 5 segundos.
- Arreglos de diseño en los tres estilos: los pasos `scan → push` muestran el estado del proyecto (antes solo después de subir), ninguna portada queda cortada contra el borde, debajo de las flechas, de los filtros o del título, las portadas sin imagen de Centrado muestran la inicial y el nombre, y en Select no hay reflejo ni kanji encima de las imágenes.
- `scripts/test.sh` ya no agrega carpetas temporales a la biblioteca de la máquina.

## 2.4.0 - 2026-12-03

- **Biblioteca**: tus proyectos como portadas, con su estado leído de git (al día, cambios sin subir, sin remoto, bloqueado por apus-guard), para subir cualquiera con `Enter` sin volver a elegir la carpeta. Lo que subís desde la ventana entra solo. La portada sale del proyecto (`icon.*`, `logo.*`, el ícono de Godot, la primera imagen del README) o la soltás encima. Tres estilos, Lateral, Centrado y Select, que se cambian arriba a la derecha. La ventana de Subir tiene pestañas para ir a la biblioteca y volver. Atajos: `C` abre en VS Code, `L` muestra lo que corrió git, `A` agrega.
- **Buscar repos** en la biblioteca (`B`): elegís una carpeta (arranca en el Escritorio), apus lista los repos que hay debajo, hasta tres niveles, y agregás los que marques.
- `apus library`: la biblioteca desde la terminal (`add`, `remove`, `scan`, `--json`).
- Lo que subís con `apus` desde la terminal, y por lo tanto desde la extensión, también entra a la biblioteca.

## 2.3.0 - 2026-10-12

- **apus-guard**: antes de subir, busca secretos escritos en el código con reglas fijas para .NET y Azure: contraseñas y usuarios de SQL Server en connection strings, `AccountKey` de Storage, `SharedAccessKey` de Service Bus y Event Hubs, claves con nombre de secreto en `appsettings*.json`, y connection strings armados en archivos `.cs`. Con algo crítico no sube nada. La ventana muestra cada hallazgo con archivo, línea, severidad, el valor tapado y qué hacer (`dotnet user-secrets`, variable de entorno, Key Vault o Managed Identity). No marca relleno como `CHANGE_ME`, `${VAR}` o referencias de Key Vault. También está en la terminal: `apus guard`.
- Con un token de GitHub (se guarda en el llavero del sistema, nunca en un archivo), apus-guard abre un issue por cada hallazgo crítico, sin repetir los que ya están abiertos.
- `apus guard init` (o **GitHub → Agregar a este repo** en la ventana) agrega un workflow de GitHub Actions que corre las mismas reglas en cada PR, comenta los hallazgos en su línea y falla el check si hay algo crítico.
- **Aerodramus**: apus-guard anota cada hallazgo en un log de la máquina, fuera de los repos y con el valor tapado, y Aerodramus es la ventana para revisarlo: los hallazgos agrupados por repo, con severidad y estado. Por cada uno: abrir el archivo en la línea exacta, copiar el arreglo, marcarlo resuelto o ignorarlo. Lo ignorado deja de frenar la subida. Se abre desde el menú Inicio o con `apus aerodramus`.
- **Push rechazado**: si GitHub tiene commits que la carpeta no tiene, la ventana ya no se queda en el error de git. Trae lo del remoto, ensaya el merge sin tocar la carpeta y ofrece una salida: **Traer y continuar** si no choca nada; si hay choques, muestra los archivos y deja elegir entre **Traer cambios remotos (rebase)** y **Sobrescribir remoto (force push)**, con advertencia y atado al commit que se vio. Si quedás a mitad de resolver, ofrece **Continuar** o **Cancelar**.
- **Instalar es abrir el programa.** Bajás `apusw.exe`, lo abrís, y pregunta si instalarlo: queda en el menú Inicio, en el escritorio y en el PATH, y se desinstala desde "Aplicaciones instaladas". Sin permisos de administrador. Si abrís una versión más nueva, ofrece actualizar la instalada. Con un solo `.exe` alcanza: el instalador arma el de la terminal, el de la ventana y el de Aerodramus.
- `apus install` y `apus uninstall`, también en Linux (`~/.local/bin` y el menú de aplicaciones) y macOS. Instaladores de una línea: `scripts/install.ps1` y `scripts/install.sh`.
- Logo nuevo: el vencejo (*Apus affinis*) visto desde abajo, sobre un cuadrado crema. Está en `assets/apus.svg` y los íconos salen de ahí; en los tamaños chicos va como silueta, para que se lea nítido en la barra de tareas.
- Los `.exe` tienen su ícono, nombre y versión. La ventana también: antes aparecía el globo de Edge.
- La ventana, rediseñada con los colores del vencejo, en tema claro y oscuro, sin imágenes adentro.
- Se fue `scripts/atajo.ps1`: el instalador hace los accesos.

## 2.2.0 - 2026-09-18

- `apus --json`: al terminar, una línea JSON en stdout con el desenlace (si hizo el commit, cuál, si subió, a dónde) y, si falló, el motivo en una palabra (`offline`, `auth`, `notFound`, `behind`, `noRemote`…). Los programas que usan apus, como la extensión de VS Code, ya no tienen que leer los mensajes en castellano. Con `--json` apus nunca pregunta nada.
- Sin conexión, el error lo dice: "sin conexión con el remoto", y que el commit quedó guardado. Antes era un "el push falló" sin pista.
- El repo de la URL que no existe (borrado, renombrado o sin acceso) también tiene su pista.

**Arreglos**

- Después de subir, apus mostraba la URL del remoto tal cual: si tenía un token (`https://usuario:token@github.com/…`), se imprimía. Ahora sale sin usuario ni token.

## 2.1.0 - 2026-09-17

- Ventana nueva: **carpeta + URL + Subir**. Si la carpeta no es un repo lo inicializa, pone la URL como `origin` y sube todo.
- Avisa antes de cambiar el remoto de una carpeta, se niega a subir una subcarpeta de otro repo y explica el rechazo cuando el repo de GitHub ya tiene archivos.
- `apusw.exe`: el binario de ventana para Windows. No abre terminal, ni la suya ni la de cada `git`; los errores aparecen en un cuadro de diálogo.
- Si el puerto 7373 está ocupado, la ventana usa uno libre en vez de fallar.
- El servidor local además valida la cabecera `Host`.
- Proyecto ordenado en `assets/`, `scripts/`, `tools/` y `ui/`; builds en `dist/`; CI en GitHub Actions.
- Pruebas de Go para el flujo de la ventana y para la detección del binario de ventana.
- Binarios un 30% más chicos (sin información de depuración).

**Arreglos**

- `apus.sh` leía las respuestas de la terminal aunque llegaran por un pipe, y se quedaba esperando el teclado.
- Los scripts de PowerShell no andaban en Windows PowerShell 5.1: sin BOM, los acentos y el guion largo rompían el parseo.
- El estado "rama sin publicar" se mostraba como "sin remoto".
- Se quitó código muerto (`FileChange.Label`, `Repo.Clean`, el campo `Behind` y el parámetro `paths` de `Push`).

## 2.0.0

- apus deja de crear repos y de elegirlos desde tu cuenta de GitHub: el remoto lo decidís vos.
- Se quitan `--link` y la dependencia de `gh`.
- La ventana pasa a ser una lista con un botón **Subir** por repo.
- Se distingue "sin remoto" de "rama sin publicar".

## 1.2.0

- Binario en Go, nativo en Windows y Linux, con la misma batería de pruebas que el script.
- `apus ui`: interfaz en el navegador, servida por el mismo binario.
- `apus status` (y `--json` para Waybar).
- Atajo de escritorio con ícono propio, que se apaga al cerrar la ventana.

## 1.1.0

- Vinculación interactiva: `git init`, elegir o crear el repo en GitHub, o pegar una URL.

## 1.0.0

- `apus.sh`: `add` + `commit` + `push` en un comando, con mensaje automático, upstream automático y códigos de salida.

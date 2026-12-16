# Instalador de SuperCreate

Ejecutable sin dependencias (Go, sin cgo) que deja listo el perfil del pack: instala NeoForge, crea el perfil y coloca la lanzadera (`-javaagent`), que baja los mods en el primer "Jugar". Lee `cliente.json` de GitHub.

Launchers: oficial (perfil completo), Prism (instancia), CurseForge (parcha una instancia "SuperCreate" o genera el zip para importar) y "otra carpeta" (muestra el argumento de Java a pegar).

## Uso
- **Windows**: doble clic a `SuperCreate-Instalador.exe`. Abre una ventana (WebView2, el motor de Edge que ya trae Windows 10/11) con los pasos Bienvenida → Launcher → Opciones (memoria) → Instalación → Listo. Si el equipo no tiene WebView2, avisa con un cuadro de diálogo y ofrece seguir en modo texto o abrir la página de descarga de Microsoft.
- **Mac/Linux**, o Windows con `--consola`: la versión de texto de siempre.
- `--desinstalar`: quita el perfil SuperCreate del launcher oficial (respalda y dice qué carpetas borrar a mano). En la ventana es el enlace "Desinstalar" del pie.
- Pruebas/soporte: `--launcher oficial|prism|curseforge|otra --si --lanzadera <jar> --cliente <cliente.json> --carpeta <dir> --ram <GB>`. En Windows, `--launcher`, `--si`, `--desinstalar` o `--consola` usan la consola (se abre una propia; si la salida está redirigida a un archivo, se respeta).

## Código
- `main.go`: flujo (rutas, NeoForge, lanzadera, los cuatro launchers, desinstalar). Solo habla con un `reportero` (`reporte.go`): `consola` en texto, `gui` en la ventana (`gui_windows.go` + `gui.html`). Abrir `gui.html` en un navegador muestra una vista previa con datos de ejemplo (`#pantalla=launcher|opciones|instalando|listo|error|confirmar`).
- `perfil.go`: edición pura de archivos de launchers (probada en `instalador_test.go`).
- `red.go`: descargas, Java portátil, reparación del Minecraft base.
- `arte/`: arte original (logo y cabecera en SVG, icono 128 px del perfil). `herramientas/arte/` (módulo aparte) rasteriza los PNG: `cd herramientas/arte && go run .`
- `winres/`: icono, manifiesto (DPI por monitor, Common Controls v6, sin elevación) y datos de versión del .exe; `rsrc_windows_amd64.syso` se genera con
  `cd winres && go run github.com/tc-hib/go-winres@v0.3.3 make --in winres.json --out ../rsrc` (y luego borrar el `_386.syso`).

## Detalles
- Launcher oficial: **un solo perfil**. Tras el instalador de NeoForge se quita el perfil `NeoForge` que él agrega (clave y nombre "NeoForge", tipo custom, `lastVersionId` = `neoforge-<ver>` y solo las claves que pone él o el launcher). Si el jugador lo personalizó (carpeta, argumentos, nombre) se deja y se avisa; los perfiles con clave aleatoria (los que crea el jugador) nunca se tocan. Se hace en `launcher_profiles.json` y, si existe, en `launcher_profiles_microsoft_store.json` (el de la app de la Store, donde NeoForge también escribe), con respaldo `.bak-supercreate-*`.
- El perfil SuperCreate lleva icono propio (`"icon": "data:image/png;base64,..."`, PNG 128x128 de `arte/icono-128.png`, embebido).
- `-javaagent`: solo se usa la ruta del jar tal cual si es ASCII y sin espacios (el launcher oficial parte los argumentos por espacios y una JVM que no resuelve el agente muere sin log). Si no: ruta corta 8.3, copia en `%ProgramData%\SuperCreate\` (Windows) o `~/.supercreate-agente/` (Mac/Linux), y como último recurso ruta relativa con aviso.
- Linux/Mac: con doble clic (sin terminal) se vuelve a abrir en un emulador de terminal (`so_otros.go`); si no hay ninguno, avisa y sale en vez de repetir la pregunta.
- Agrega "SuperCreate" (`traded-malcolm.tun.ply.gg`, túnel playit) al principio de `servers.dat` en esas mismas carpetas, solo si esa IP no está ya; conserva el resto de la lista (respaldo `servers.dat.bak-supercreate`). Código en `servidores.go`.
- Crea `.supercreate/perfil-supercreate` en la carpeta de juego de los perfiles que crea (oficial, Prism, zip de CurseForge); el actualizador solo aparta mods ajenos donde existe.
- CurseForge: `javaArgsOverride` no está verificado en vivo; si la clave no existía, el instalador avisa y dice dónde pegar el argumento.
- En Windows, java y tasklist se lanzan sin ventana (`CREATE_NO_WINDOW`). WebView2 guarda su caché en `%LOCALAPPDATA%\SuperCreate\WebView2`.

## Compilar
```
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o dist/SuperCreate-Instalador.exe .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/SuperCreate-Instalador-linux .
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o dist/SuperCreate-Instalador-mac-arm64 .
go test ./... && go vet ./... && GOOS=windows go vet ./...
```

## Firma y SmartScreen
El .exe no está firmado: Windows SmartScreen mostrará "Windows protegió su PC / Editor desconocido" (Más información → Ejecutar de todas formas). Opciones sin costo: publicar el SHA-256 junto a la descarga, distribuirlo también dentro de un .zip desde los Releases de GitHub, y la reputación de SmartScreen sube sola con las descargas. Para quitar el aviso de verdad hace falta firmar (certificado de firma de código OV/EV, Azure Trusted Signing, o SignPath Foundation, que firma gratis proyectos de código abierto).

# Instalador de SuperCreate

Ejecutable sin dependencias (Go) que deja listo el perfil del pack: instala NeoForge, crea el perfil y coloca la lanzadera (`-javaagent`), que baja los mods en el primer "Jugar". Lee `cliente.json` de GitHub.

Launchers: oficial (perfil completo), Prism (instancia), CurseForge (parcha una instancia "SuperCreate" o genera el zip para importar) y "otra carpeta" (muestra el argumento de Java a pegar).

## Uso
Doble clic a `SuperCreate-Instalador.exe` y seguir las preguntas. Opciones: `--desinstalar` (quita el perfil oficial, respalda y dice qué carpetas borrar a mano).
Pruebas: `--launcher oficial|prism|curseforge|otra --si --lanzadera <jar> --cliente <cliente.json> --carpeta <dir>`.

## Compilar
```
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/SuperCreate-Instalador.exe .
go test ./...
```
(`GOOS=linux`, o `darwin GOARCH=arm64`, para los otros.)

# SuperCreate — pack de jugadores

Pack para el servidor **SuperCreate** (Minecraft 1.21.1 · NeoForge 21.1.268).
Se actualiza solo con [packwiz](https://packwiz.infra.link/): al abrir el juego descarga únicamente lo que cambió.

## Instalar (una sola vez)
1. Instala **Prism Launcher**.
2. Descarga `SuperCreate-Prism.zip` (en *Releases*) y arrástralo a Prism.
3. Dale al menos **6 GB** de RAM a la instancia.
4. Ábrelo: la primera vez descarga todos los mods; después solo los cambios.
5. Activa en el juego **Fresh Animations** (Resource Packs) y, si tienes tarjeta gráfica dedicada, **Complementary Reimagined** (Shader Packs). Con gráfica integrada, juega sin shader o con **MakeUp Ultra Fast**.

## Instalador (recomendado, cualquier launcher)
Descarga **SuperCreate-Instalador.exe** de la [última release del instalador](https://github.com/Jose-5011/supercreate-pack/releases/tag/instalador-v1.1.2) y ábrelo.
Instala NeoForge, crea el perfil **SuperCreate** en tu launcher (oficial, Prism o CurseForge; en otros te dice qué pegar) y le pone el actualizador:
cada vez que le des **Jugar**, baja solo lo que cambió del pack antes de que cargue el juego. No hay que volver a correr nada.
**Linux / Mac**: usa `SuperCreate-Instalador-linux` o `-mac-arm64` de la [release 2.1.1](https://github.com/Jose-5011/supercreate-pack/releases/tag/instalador-v2.1.1-prueba) (las anteriores se atoraban al abrirlas con doble clic). Si no abre: `chmod +x` y ejecútalo desde una terminal.
Windows puede avisar "editor desconocido" (no está firmado): *Más información → Ejecutar de todas formas*.

## Alternativa sin instalador (Windows)
1. Crea un perfil de Minecraft **1.21.1** con **NeoForge 21.1.268** en tu launcher.
2. Descarga [`Actualizar SuperCreate.bat`](actualizador/Actualizar%20SuperCreate.bat) y ábrelo (doble clic). La primera vez te pregunta en qué perfil instalar.
3. Ábrelo antes de jugar cada vez que haya cambios: baja solo lo nuevo, verifica cada archivo y quita lo que ya no va.
   Tus otros mods no se tocan (solo borra lo que él mismo instaló). Para cambiar de perfil, presiona **C** al iniciar.

Mantenimiento: después de `packwiz refresh` corre `python3 tools/cliente-json.py` (genera `cliente.json`, la lista que usa el actualizador).

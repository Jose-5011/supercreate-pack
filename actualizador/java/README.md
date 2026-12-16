# Actualizador Java (agente)

Dos jars: `supercreate-actualizador.jar` (lanzadera, `-javaagent`, casi no cambia) y `nucleo.jar` (sincroniza y muestra la ventana; la lanzadera lo baja según `cliente.json`, así se autoactualiza).

- Compilar: `./build.sh` (JDK 21; usa `JAVA_HOME` si `javac` no está en el PATH). Deja los jars en `build/`.
- Probar (sin pantalla): `./probar.sh`.
- Publicar: sube los dos jars a la release `actualizador-v<version>` (versiones en `versiones.json`), luego `python3 tools/cliente-json.py` y push. Si cambias el núcleo, sube su `version` en `versiones.json`.
- Uso: el launcher lleva `-javaagent:<gameDir>/supercreate-actualizador.jar`. Bitácora y núcleo en `<gameDir>/.supercreate/`.
- La ventana de progreso corre en un proceso aparte (`mx.supercreate.actualizador.Ventana`, con `javaw`); dentro del juego no se toca AWT. Sin ventana en Mac ni en Linux sin `DISPLAY`.
- Si `cliente.json` trae `servidor` ({nombre, ip}), el núcleo lo pone al principio de `servers.dat` cuando esa IP no está (conserva el resto, respaldo `servers.dat.bak-supercreate`; un archivo ilegible no se toca). Código en `Servidores.java`.
- Los jars ajenos de `mods/` solo se apartan en la primera corrida si existe `<gameDir>/.supercreate/perfil-supercreate` (lo crea el instalador).
- Propiedades: `-Dsupercreate.manifiesto=URL|file://…` (otro cliente.json), `-Dsupercreate.soloRevisar=true` (solo cuenta lo que bajaría), `-Dsupercreate.sinVentana=true`, `-Dsupercreate.pruebas=true` (permite `file://` y `http://127.0.0.1`; si no, solo `https://`), `-Dsupercreate.sinAvanceSeg=N` (segundos sin avance para cancelar una descarga; 60 por defecto).

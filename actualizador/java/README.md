# Actualizador Java (agente)

Dos jars: `supercreate-actualizador.jar` (lanzadera, `-javaagent`, casi no cambia) y `nucleo.jar` (sincroniza y muestra la ventana; la lanzadera lo baja según `cliente.json`, así se autoactualiza).

- Compilar: `./build.sh` (JDK 21; usa `JAVA_HOME` si `javac` no está en el PATH). Deja los jars en `build/`.
- Probar (sin pantalla): `./probar.sh`.
- Publicar: sube los dos jars a la release `actualizador-v<version>` (versiones en `versiones.json`), luego `python3 tools/cliente-json.py` y push. Si cambias el núcleo, sube su `version` en `versiones.json`.
- Uso: el launcher lleva `-javaagent:<gameDir>/supercreate-actualizador.jar`. Bitácora y núcleo en `<gameDir>/.supercreate/`.
- Propiedades: `-Dsupercreate.manifiesto=URL|file://…` (otro cliente.json), `-Dsupercreate.soloRevisar=true` (solo cuenta lo que bajaría).

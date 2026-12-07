#!/bin/bash
# Compila los dos jars en build/. Uso: ./build.sh   (JAVA_HOME opcional)
set -e
cd "$(dirname "$0")"
JB=${JAVA_HOME:+$JAVA_HOME/bin/}
rm -rf build && mkdir -p build/clases/nucleo build/clases/lanzadera
${JB}javac --release 21 -Xlint:all -d build/clases/nucleo src/mx/supercreate/actualizador/*.java
${JB}javac --release 21 -Xlint:all -d build/clases/lanzadera src/mx/supercreate/lanzadera/*.java
# fecha fija en el jar para que el mismo código dé el mismo sha256
${JB}jar --create --date 2026-01-01T00:00:00Z --file build/nucleo.jar -C build/clases/nucleo .
printf 'Premain-Class: mx.supercreate.lanzadera.Lanzadera\n' > build/manifest.txt
${JB}jar --create --date 2026-01-01T00:00:00Z --file build/supercreate-actualizador.jar --manifest build/manifest.txt -C build/clases/lanzadera .
sha256sum build/*.jar

#!/bin/bash
# Pruebas de la lanzadera + núcleo en Linux sin pantalla. Uso: ./probar.sh   (antes: ./build.sh)
set -u
cd "$(dirname "$0")"
JH=${JAVA_HOME:-/var/lib/pufferpanel/binaries/jdk-21.0.12.1+1}
JAVA=$JH/bin/java
T=/tmp/supercreate-prueba-actualizador
rm -rf $T; mkdir -p $T/web $T/clases
$JH/bin/javac --release 21 -d $T/clases prueba/Falso.java
B=$PWD/build
fallos=0
ok()  { echo "  OK   $1"; }
mal() { echo "  FALLA $1"; fallos=$((fallos+1)); }
chk() { if eval "$2"; then ok "$1"; else mal "$1"; fi; }

# Archivos falsos del "pack"
for n in a b c; do echo "contenido $n" > $T/web/$n.jar; done
h() { sha1sum $1 | cut -d' ' -f1; }
sha() { sha256sum $1 | cut -d' ' -f1; }
cp $B/nucleo.jar $T/web/nucleo-1.jar
# Un núcleo "nuevo" distinto (mismo código + archivo extra) para el caso 7
mkdir -p $T/n2 && (cd $T/n2 && unzip -q $B/nucleo.jar && echo x > extra.txt && $JH/bin/jar --create --file $T/web/nucleo-2.jar -C . .)

manifiesto() { # $1=archivo de salida $2..=lista de jars del pack  ;  núcleo según $NUC
  local out=$1; shift; local fs="" sep=""
  for n in "$@"; do fs="$fs$sep{\"path\":\"mods/$n.jar\",\"url\":\"file://$T/web/$n.jar\",\"algo\":\"sha1\",\"hash\":\"${HASH_MALO:-$(h $T/web/$n.jar)}\"}"; sep=","; done
  cat > $out <<J
{"version":"9.9.9","minecraft":"1.21.1","neoforge":"21.1.268",
 "nucleo":{"version":"$NUC","url":"file://$T/web/nucleo-$NUC.jar","sha256":"$(sha $T/web/nucleo-$NUC.jar)"},
 "files":[$fs]}
J
}
correr() { # $1=gameDir ; imprime la salida del juego
  mkdir -p $1
  $JAVA -Djava.awt.headless=true -Dsupercreate.manifiesto=file://$T/cliente.json -javaagent:$B/supercreate-actualizador.jar \
    -cp $T/clases Falso --gameDir $1 2>&1
}
log() { cat $1/.supercreate/actualizador.log; }

echo "== Caso 1: instalación limpia"
NUC=1; manifiesto $T/cliente.json a b c
G=$T/g1; out=$(correr $G)
chk "el juego arrancó" '[[ $out == *"JUEGO ARRANCÓ"* ]]'
chk "mods a b c instalados" '[[ $out == *"MODS: a.jar b.jar c.jar"* ]]'
chk "estado guardado" 'grep -q "mods/a.jar" $G/.supercreate-actualizador.json'
chk "núcleo en .supercreate" '[ -f $G/.supercreate/nucleo-1.jar ] && [ -f $G/.supercreate/cliente.json ]'

echo "== Caso 2: segunda corrida sin cambios"
n0=$(grep -c "bajado" $G/.supercreate/actualizador.log)
out=$(correr $G)
chk "no bajó nada nuevo" '[ $(grep -c "bajado" $G/.supercreate/actualizador.log) = $n0 ]'
chk "el juego arrancó" '[[ $out == *"JUEGO ARRANCÓ"* ]]'

echo "== Caso 3: quitar un archivo del manifiesto lo borra"
manifiesto $T/cliente.json a b
out=$(correr $G)
chk "c.jar borrado" '[ ! -e $G/mods/c.jar ] && [ -e $G/mods/a.jar ]'
chk "log dice 1 quitados" 'log $G | grep -q "0 nuevos, 1 quitados"'

echo "== Caso 4: jar ajeno sin estado se aparta"
G4=$T/g4; mkdir -p $G4/mods; echo ajeno > $G4/mods/otro.jar; echo nota > $G4/mods/leeme.txt
out=$(correr $G4)
chk "otro.jar en _desactivados_supercreate" '[ -f $G4/mods/_desactivados_supercreate/otro.jar ] && [ ! -e $G4/mods/otro.jar ]'
chk "leeme.txt intacto, pack instalado" '[ -f $G4/mods/leeme.txt ] && [ -f $G4/mods/a.jar ]'

echo "== Caso 5: hash malo no reemplaza y el juego arranca"
G5=$T/g5; mkdir -p $G5/mods; echo viejo > $G5/mods/a.jar
HASH_MALO=0000000000000000000000000000000000000000 manifiesto $T/cliente.json a
out=$(correr $G5)
chk "el juego arrancó" '[[ $out == *"JUEGO ARRANCÓ"* ]]'
chk "a.jar conserva su contenido" '[ "$(cat $G5/mods/a.jar)" = viejo ]'
chk "sin .part sobrante" '[ -z "$(ls $G5/mods/*.part 2>/dev/null)" ]'
chk "log registra el fallo" 'log $G5 | grep -q "FALLÓ mods/a.jar"'

echo "== Caso 6: manifiesto inaccesible, usa caché"
manifiesto $T/cliente.json a b
G6=$T/g6; correr $G6 >/dev/null
rm -f $G6/mods/b.jar $T/cliente.json   # el manifiesto ya no existe
out=$(correr $G6)
chk "el juego arrancó" '[[ $out == *"JUEGO ARRANCÓ"* ]]'
chk "usó el caché y repuso b.jar" '[ -f $G6/mods/b.jar ] && log $G6 | grep -q "se usa el caché"'
rm -rf $G6/.supercreate/cliente.json; out=$(correr $G6)
chk "sin caché tampoco: arranca igual" '[[ $out == *"JUEGO ARRANCÓ"* ]]'

echo "== Caso 7: núcleo nuevo en el manifiesto"
NUC=1; manifiesto $T/cliente.json a b; G7=$T/g7; correr $G7 >/dev/null
NUC=2; manifiesto $T/cliente.json a b; out=$(correr $G7)
chk "nucleo-2 bajado y nucleo-1 borrado" '[ -f $G7/.supercreate/nucleo-2.jar ] && [ ! -e $G7/.supercreate/nucleo-1.jar ]'
chk "el juego arrancó" '[[ $out == *"JUEGO ARRANCÓ"* ]]'
chk "el núcleo nuevo se usó (y sincronizó)" 'log $G7 | grep -q "Bajando núcleo 2" && [ $(log $G7 | grep -c "\[nucleo\] Pack") = 2 ]'

echo "== Extra: soloRevisar sobre el cliente.json real de GitHub"
out=$($JAVA -Djava.awt.headless=true -Dsupercreate.soloRevisar=true -javaagent:$B/supercreate-actualizador.jar -cp $T/clases Falso --gameDir $T/real 2>&1)
echo "  $out" | head -3
chk "lista archivos sin bajar" '[[ $out == *"soloRevisar: pack"* ]] && [ -z "$(ls $T/real/mods 2>/dev/null)" ]'

rm -rf $T
[ $fallos = 0 ] && echo "TODO BIEN" || { echo "$fallos FALLAS"; exit 1; }

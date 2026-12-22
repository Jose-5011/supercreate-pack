#!/usr/bin/env python3
"""Genera cliente.json (lista de archivos del cliente con URL y hash) para el actualizador universal.
Correr después de `packwiz refresh`, en cada cambio del pack: python3 tools/cliente-json.py"""
import glob, hashlib, json, os, tomllib, urllib.parse
os.chdir(os.path.join(os.path.dirname(__file__), '..'))
pack = tomllib.load(open('pack.toml', 'rb'))
files = []
for f in sorted(glob.glob('*/*.pw.toml')):
    m = tomllib.load(open(f, 'rb'))
    if m.get('side') == 'server': continue
    dl = m['download']
    url = dl.get('url')
    if not url:  # modo metadata:curseforge: CDN público de CurseForge (files/<id/1000>/<id%1000>/<archivo>)
        fid = m['update']['curseforge']['file-id']
        url = f"https://mediafilez.forgecdn.net/files/{fid // 1000}/{fid % 1000}/{urllib.parse.quote(m['filename'])}"
    e = {'path': f"{os.path.dirname(f)}/{m['filename']}", 'url': url, 'algo': dl['hash-format'], 'hash': dl['hash']}
    if m.get('option', {}).get('optional'):  # el jugador lo puede apagar desde la pantalla del mod (Mods > SuperCreate > Config)
        e.update(opcional=os.path.basename(f)[:-len('.pw.toml')], nombre=m['name'], nota=m['option'].get('description', ''))
    files.append(e)
# Ajustes por defecto (preserve = true en index.toml): el actualizador los pone solo si faltan
REPO_RAW = 'https://raw.githubusercontent.com/Jose-5011/supercreate-pack/main/'
for e in tomllib.load(open('index.toml', 'rb'))['files']:
    if e.get('preserve') and not e.get('metafile'):
        files.append({'path': e['file'], 'url': REPO_RAW + urllib.parse.quote(e['file']), 'algo': 'sha256',
                      'hash': hashlib.sha256(open(e['file'], 'rb').read()).hexdigest(), 'preservar': True})
    elif not e.get('metafile') and e['file'].startswith(('mods/', 'resourcepacks/', 'shaderpacks/')):  # archivo propio en el repo (p. ej. shader parchado)
        files.append({'path': e['file'], 'url': REPO_RAW + urllib.parse.quote(e['file']), 'algo': 'sha256',
                      'hash': hashlib.sha256(open(e['file'], 'rb').read()).hexdigest()})
# Jars del actualizador Java (actualizador/java/build/, lo genera build.sh); versiones y nombres en versiones.json
vers = json.load(open('actualizador/java/versiones.json'))
def asset(k):
    v, jar = vers[k]['version'], f"actualizador/java/build/{vers[k]['archivo']}"
    if not os.path.exists(jar): raise SystemExit(f"Falta {jar}: corre actualizador/java/build.sh primero")
    return {'version': v, 'url': f"https://github.com/Jose-5011/supercreate-pack/releases/download/actualizador-v{v}/{vers[k]['archivo']}",
            'sha256': hashlib.sha256(open(jar, 'rb').read()).hexdigest()}
out = {'version': pack['version'], 'minecraft': pack['versions']['minecraft'], 'neoforge': pack['versions']['neoforge'],
       'servidor': {'nombre': 'SuperCreate (nube)', 'ip': '216.225.144.246:9025'},  # el núcleo lo pone en servers.dat si falta
       'nucleo': asset('nucleo'), 'lanzadera': asset('lanzadera'), 'files': files}
json.dump(out, open('cliente.json', 'w'), indent=1, ensure_ascii=False)
print(f"cliente.json: {pack['version']}, {len(files)} archivos")

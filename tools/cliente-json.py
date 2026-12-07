#!/usr/bin/env python3
"""Genera cliente.json (lista de archivos del cliente con URL y hash) para el actualizador universal.
Correr después de `packwiz refresh`, en cada cambio del pack: python3 tools/cliente-json.py"""
import glob, json, os, tomllib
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
        url = f"https://mediafilez.forgecdn.net/files/{fid // 1000}/{fid % 1000}/{m['filename']}"
    files.append({'path': f"{os.path.dirname(f)}/{m['filename']}", 'url': url, 'algo': dl['hash-format'], 'hash': dl['hash']})
out = {'version': pack['version'], 'minecraft': pack['versions']['minecraft'], 'neoforge': pack['versions']['neoforge'], 'files': files}
json.dump(out, open('cliente.json', 'w'), indent=1, ensure_ascii=False)
print(f"cliente.json: {pack['version']}, {len(files)} archivos")

@echo off
title Actualizador SuperCreate
rem Baja la ultima version del actualizador desde GitHub y la ejecuta (no hace falta reemplazar este archivo).
powershell -NoProfile -ExecutionPolicy Bypass -Command "[Net.ServicePointManager]::SecurityProtocol='Tls12'; $w=New-Object Net.WebClient; iex ([Text.Encoding]::UTF8.GetString($w.DownloadData('https://raw.githubusercontent.com/Jose-5011/supercreate-pack/main/actualizador/actualizar.ps1')))"
pause

# Actualizador de SuperCreate para cualquier launcher (CurseForge, Prism, Modrinth App, oficial, ATLauncher...).
# Lo baja y ejecuta "Actualizar SuperCreate.bat" cada vez, así que siempre corre la última versión de este script.
# Sincroniza mods/, resourcepacks/ y shaderpacks/ del perfil con cliente.json del repo: baja lo nuevo, verifica el hash
# y borra solo lo que este actualizador instaló antes y ya no está en el pack (tus otros mods no se tocan).
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
try { [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12 } catch {}
$Repo = if ($env:SC_REPO) { $env:SC_REPO } else { 'https://raw.githubusercontent.com/Jose-5011/supercreate-pack/main' }  # SC_REPO: solo para pruebas
$StateName = '.supercreate-actualizador.json'
$Saved = Join-Path $env:APPDATA 'SuperCreate\carpeta.txt'
$web = New-Object Net.WebClient
$web.Headers.Add('User-Agent', 'SuperCreate-actualizador')

function Get-GameDir([string]$d) {
    # Prism/MultiMC guardan el juego en <instancia>\minecraft o \.minecraft
    foreach ($sub in 'minecraft', '.minecraft') { if (Test-Path (Join-Path $d "$sub/mods")) { return (Join-Path $d $sub) } }
    return $d
}

function Find-Candidates {
    $roots = @("$env:USERPROFILE\curseforge\minecraft\Instances", "$env:APPDATA\PrismLauncher\instances", "$env:APPDATA\ModrinthApp\profiles",
               "$env:APPDATA\com.modrinth.theseus\profiles", "$env:APPDATA\ATLauncher\instances")
    $out = @()
    foreach ($r in $roots) {
        if (-not (Test-Path $r)) { continue }
        foreach ($i in Get-ChildItem $r -Directory -ErrorAction SilentlyContinue) {
            $g = Get-GameDir $i.FullName
            if (Test-Path (Join-Path $g 'mods')) { $out += $g }
        }
    }
    if (Test-Path "$env:APPDATA\.minecraft") { $out += "$env:APPDATA\.minecraft" }
    # Primero las que ya actualizamos antes o se llaman SuperCreate
    return $out | Sort-Object { -not ((Test-Path (Join-Path $_ $StateName)) -or ($_ -like '*SuperCreate*')) }, { $_ }
}

function Select-GameDir {
    $c = @(Find-Candidates)
    Write-Host "`n¿En qué perfil instalo SuperCreate?" -ForegroundColor Cyan
    for ($i = 0; $i -lt $c.Count; $i++) { Write-Host ("  {0}) {1}" -f ($i + 1), $c[$i]) }
    Write-Host "  0) Otra carpeta (elegirla en una ventana)"
    while ($true) {
        $a = Read-Host 'Número'
        if ($a -match '^\d+$' -and [int]$a -ge 1 -and [int]$a -le $c.Count) { return $c[[int]$a - 1] }
        if ($a -eq '0') {
            Add-Type -AssemblyName System.Windows.Forms
            $dlg = New-Object System.Windows.Forms.FolderBrowserDialog
            $dlg.Description = 'Carpeta del perfil (la que tiene options.txt o la carpeta mods)'
            if ($dlg.ShowDialog() -eq 'OK') { return (Get-GameDir $dlg.SelectedPath) }
        }
    }
}

Write-Host '=== Actualizador de SuperCreate ===' -ForegroundColor Green
$dir = $null
if (Test-Path $Saved) {
    $dir = (Get-Content $Saved -Raw).Trim()
    Write-Host "Perfil: $dir   (presiona C en 3 s para elegir otro)"
    try {
        $t = [DateTime]::Now.AddSeconds(3)
        while ([DateTime]::Now -lt $t) {
            if ([Console]::KeyAvailable) { if ([Console]::ReadKey($true).Key -eq 'C') { $dir = $null }; break }
            Start-Sleep -Milliseconds 100
        }
    } catch {}  # sin consola interactiva (p. ej. comando previo al lanzamiento en Prism): se queda el guardado
}
if (-not $dir -or -not (Test-Path $dir)) {
    $dir = Select-GameDir
    New-Item -ItemType Directory -Force (Split-Path $Saved) | Out-Null
    Set-Content $Saved $dir
}
Write-Host "Perfil: $dir"

$pack = [Text.Encoding]::UTF8.GetString($web.DownloadData("$Repo/cliente.json")) | ConvertFrom-Json
Write-Host "Pack $($pack.version) - necesita Minecraft $($pack.minecraft) con NeoForge $($pack.neoforge)`n"

$statePath = Join-Path $dir $StateName
$old = if (Test-Path $statePath) { @((Get-Content $statePath -Raw -Encoding UTF8 | ConvertFrom-Json).files) } else { $null }
$want = @{}
$new = 0; $fail = @()
$offList = Join-Path $dir 'config/supercreate-mods-apagados.txt'  # mods opcionales que el jugador apagó desde el juego
$apagados = if (Test-Path $offList) { @(Get-Content $offList -Encoding UTF8 | ForEach-Object { $_.Trim() } | Where-Object { $_ }) } else { @() }
foreach ($f in $pack.files) {
    $dst = Join-Path $dir $f.path
    if ($f.preservar) {  # ajuste por defecto: solo si falta; nunca se pisa ni se borra
        if ($f.path -notmatch '^(options\.txt|config(/(?!\.\.?(/|$))[A-Za-z0-9_. +-]+)+)$' -or (Test-Path $dst)) { continue }
    } else {
        if ($f.path -notmatch '^(mods|resourcepacks|shaderpacks)/[^/\\]+$') { continue }  # nunca escribir fuera de esas carpetas
        $want[$f.path] = $true
        if ($f.opcional -and $apagados -contains $f.opcional) {  # apagado: se guarda como .disabled y no se baja
            if (Test-Path $dst) { Move-Item -Force $dst "$dst.disabled" }
            continue
        }
        if (-not (Test-Path $dst) -and (Test-Path "$dst.disabled")) { Move-Item "$dst.disabled" $dst }  # encendido de nuevo: si el hash no cuadra se rebaja abajo
        if ((Test-Path $dst) -and (Get-FileHash $dst -Algorithm $f.algo).Hash -eq $f.hash) { continue }
    }
    Write-Host "  bajando $($f.path)"
    New-Item -ItemType Directory -Force (Split-Path $dst) | Out-Null
    try {
        $web.DownloadFile($f.url, "$dst.part")
        if ((Get-FileHash "$dst.part" -Algorithm $f.algo).Hash -ne $f.hash) { throw 'hash distinto' }
        Move-Item -Force "$dst.part" $dst
        $new++
    } catch {
        Remove-Item "$dst.part" -ErrorAction SilentlyContinue
        $fail += "$($f.path): $($_.Exception.Message)"
    }
}

# Quitar lo que ya no está en el pack
$gone = @()
if ($null -ne $old) {
    $gone = @($old | Where-Object { -not $want[$_] -and $_ -match '^(mods|resourcepacks|shaderpacks)/[^/\\]+$' -and ((Test-Path (Join-Path $dir $_)) -or (Test-Path (Join-Path $dir "$_.disabled"))) })
} else {
    # Primera vez: puede haber jars de un zip viejo que chocan (p. ej. otro Sodium). Se pregunta antes de borrar.
    $extra = @(Get-ChildItem (Join-Path $dir 'mods') -Filter *.jar -ErrorAction SilentlyContinue | ForEach-Object { "mods/$($_.Name)" } | Where-Object { -not $want[$_] })
    if ($extra.Count -gt 0) {
        Write-Host "`nEn mods/ hay $($extra.Count) archivo(s) que no son del pack:" -ForegroundColor Yellow
        $extra | ForEach-Object { Write-Host "  $_" }
        if ((Read-Host '¿Los borro? Si es un perfil solo para SuperCreate, di S (S/N)') -match '^[sS]') { $gone = $extra }
    }
}
foreach ($p in $gone) { Remove-Item -Force (Join-Path $dir $p) -ErrorAction SilentlyContinue; Remove-Item -Force (Join-Path $dir "$p.disabled") -ErrorAction SilentlyContinue; Write-Host "  quitado $p" }

# Guardar qué instalamos (solo lo que de verdad quedó bien)
$ok = @($want.Keys | Where-Object { (Test-Path (Join-Path $dir $_)) -or (Test-Path (Join-Path $dir "$_.disabled")) } | Sort-Object)
@{ version = $pack.version; files = $ok } | ConvertTo-Json | Set-Content $statePath -Encoding UTF8

Write-Host ""
if ($fail.Count -gt 0) {
    Write-Host "Fallaron $($fail.Count) descarga(s); vuelve a correrlo:" -ForegroundColor Red
    $fail | ForEach-Object { Write-Host "  $_" }
    exit 1
}
Write-Host "Listo: SuperCreate $($pack.version) ($new nuevo(s), $($gone.Count) quitado(s)). Ya puedes abrir el juego." -ForegroundColor Green

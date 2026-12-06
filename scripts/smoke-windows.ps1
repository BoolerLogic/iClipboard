# Exercises the desktop app background server and filesystem without changing the clipboard or autostart.
param([string]$Executable = 'bin\iClipboard.exe')
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
$taskDir = Join-Path (Get-Location) ('.cache\smoke\' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $taskDir | Out-Null
# Fyne stores its own preferences/cache separately from the service config.
# Keep those inside the test directory as well.
$previousAppData = $env:APPDATA
$previousLocalAppData = $env:LOCALAPPDATA
$previousUserProfile = $env:USERPROFILE
$env:USERPROFILE = $taskDir
$env:APPDATA = Join-Path $taskDir 'roaming'
$env:LOCALAPPDATA = Join-Path $taskDir 'local'
New-Item -ItemType Directory -Force -Path $env:APPDATA,$env:LOCALAPPDATA | Out-Null
$configPath = Join-Path $taskDir 'config.json'
$cfg=[pscustomobject]@{language='es';version=1;listen_host='127.0.0.1';port=8787;mdns=$false;mdns_name='iclipboard-test';autostart=$false;notifications='off';download_dir=(Join-Path $taskDir 'incoming')}
$probe = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, 0)
$probe.Start()
$cfg.port = $probe.LocalEndpoint.Port
$probe.Stop()
$cfg | Add-Member -NotePropertyName notifications -NotePropertyValue 'off' -Force
$cfg.autostart = $false
$cfg.mdns = $false
$cfg.download_dir = Join-Path $taskDir 'incoming'
$cfg | ConvertTo-Json -Depth 10 | Set-Content -LiteralPath $configPath -Encoding UTF8
$exePath = (Resolve-Path -LiteralPath $Executable).Path
$arguments = @('--config', ('"{0}"' -f $configPath), '--background', '--no-autostart')
$process = Start-Process -FilePath $exePath -ArgumentList $arguments -WindowStyle Hidden -PassThru -RedirectStandardOutput (Join-Path $taskDir 'stdout.log') -RedirectStandardError (Join-Path $taskDir 'stderr.log')
try {
    $base = 'http://127.0.0.1:' + $cfg.port

$headers=@{}
    $ready = $false
    for ($attempt=0; $attempt -lt 50; $attempt++) {
        if ($process.HasExited) { throw ('El proceso terminó: ' + (Get-Content (Join-Path $taskDir 'stderr.log') -Raw)) }
        try { $health = Invoke-RestMethod -Uri ($base + '/v1/health') -Headers $headers -TimeoutSec 1; $ready = $true; break } catch { Start-Sleep -Milliseconds 200 }
    }
    if (-not $ready -or $health.api_version -ne 1) { throw 'El servidor no respondió correctamente' }
    $setupPage = Invoke-WebRequest -UseBasicParsing -Uri ($base + '/setup') -TimeoutSec 2
    if ($setupPage.StatusCode -ne 200 -or $setupPage.Content -notmatch 'iClipboard') { throw 'La página pública de atajos no respondió' }
    $result = Invoke-RestMethod -Uri ($base + '/v1/files') -Method Post -Headers $headers -ContentType 'text/plain; charset=utf-8' -Body ([Text.Encoding]::UTF8.GetBytes('iClipboard smoke test'))
    $savedPath = Join-Path $cfg.download_dir $result.filename
    if ((Get-Content -LiteralPath $savedPath -Raw) -ne 'iClipboard smoke test') { throw 'El archivo no coincide' }
    Write-Output 'Smoke Windows OK: arranque de la app, API sin autenticación y archivo real. Portapapeles e inicio de sesión intactos.'
} finally {
    if (-not $process.HasExited) { Stop-Process -Id $process.Id -Force }
    $env:APPDATA = $previousAppData
    $env:LOCALAPPDATA = $previousLocalAppData
    $env:USERPROFILE = $previousUserProfile
}

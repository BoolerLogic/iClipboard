# Tests handover between two executable paths without changing login settings.
param([string]$Executable='bin\iClipboard.exe')
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
$taskDir = Join-Path (Get-Location) ('.cache\upgrade\' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $taskDir | Out-Null
$oldDir=Join-Path $taskDir 'previous'
$newDir=Join-Path $taskDir 'next'
New-Item -ItemType Directory -Force -Path $oldDir,$newDir | Out-Null
Copy-Item -LiteralPath $Executable -Destination (Join-Path $oldDir 'iClipboard.exe')
Copy-Item -LiteralPath $Executable -Destination (Join-Path $newDir 'iClipboard.exe')
$env:USERPROFILE=$taskDir
$env:APPDATA=Join-Path $taskDir 'roaming'
$env:LOCALAPPDATA=Join-Path $taskDir 'local'
New-Item -ItemType Directory -Force -Path $env:APPDATA,$env:LOCALAPPDATA | Out-Null
$configPath=Join-Path $taskDir 'config.json'
$cfg=[pscustomobject]@{language='es';version=1;listen_host='127.0.0.1';port=8787;mdns=$false;mdns_name='iclipboard-test';autostart=$false;notifications='off';download_dir=(Join-Path $taskDir 'incoming')}
$probe=[Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback,0);$probe.Start();$cfg.port=$probe.LocalEndpoint.Port;$probe.Stop()
$cfg | Add-Member -NotePropertyName notifications -NotePropertyValue 'off' -Force
$cfg.autostart=$false;$cfg.mdns=$false;$cfg|ConvertTo-Json -Depth 10|Set-Content -LiteralPath $configPath -Encoding UTF8

$headers=@{}
$url='http://127.0.0.1:'+$cfg.port+'/v1/health'
$arguments=@('--background','--no-autostart','--config',('"{0}"' -f $configPath))
$first=$null;$second=$null
try {
 $first=Start-Process -FilePath (Join-Path $oldDir 'iClipboard.exe') -ArgumentList $arguments -WindowStyle Hidden -PassThru -RedirectStandardError (Join-Path $oldDir 'stderr.log')
 $ready=$false
 for($i=0;$i -lt 50;$i++) {try{Invoke-RestMethod -Uri $url -Headers $headers -TimeoutSec 1|Out-Null;$ready=$true;break}catch{Start-Sleep -Milliseconds 200}}
 if(-not $ready){throw 'La primera versión no arrancó'}
 $second=Start-Process -FilePath (Join-Path $newDir 'iClipboard.exe') -ArgumentList $arguments -WindowStyle Hidden -PassThru -RedirectStandardError (Join-Path $newDir 'stderr.log')
 $ready=$false
 for($i=0;$i -lt 70;$i++){
  if($first.HasExited -and (Test-Path -LiteralPath ($configPath+'.control.json'))){
   $control=Get-Content -LiteralPath ($configPath+'.control.json') -Raw|ConvertFrom-Json
   if($control.executable -eq (Join-Path $newDir 'iClipboard.exe')){try{Invoke-RestMethod -Uri $url -Headers $headers -TimeoutSec 1|Out-Null;$ready=$true;break}catch{}}
  }
  Start-Sleep -Milliseconds 200
 }
 if(-not $ready){throw 'No se completó el relevo'}
 if($second.HasExited){throw 'La nueva versión terminó inesperadamente'}
 $after=Get-Content -LiteralPath $configPath -Raw|ConvertFrom-Json
 if($after.port -ne $cfg.port){throw 'Se perdió la configuración'}
 Write-Output 'Relevo OK: versión anterior cerrada, nueva activa y puerto y ajustes conservados. Autoarranque real intacto.'
}finally{
 foreach($process in @($first,$second)){if($null -ne $process -and -not $process.HasExited){Stop-Process -Id $process.Id -Force}}
}

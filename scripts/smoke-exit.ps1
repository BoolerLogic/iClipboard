# Regression: show a tray app, request the same exit path as Salir, then reopen.
param([string]$Executable='bin\iClipboard.exe')
$ErrorActionPreference='Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
$taskDir=Join-Path (Get-Location) ('.cache\exit\'+[guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $taskDir|Out-Null
$env:USERPROFILE=$taskDir;$env:APPDATA=Join-Path $taskDir 'roaming';$env:LOCALAPPDATA=Join-Path $taskDir 'local'
New-Item -ItemType Directory -Force -Path $env:APPDATA,$env:LOCALAPPDATA|Out-Null
$configPath=Join-Path $taskDir 'config.json'
$cfg=[pscustomobject]@{language='es';version=1;listen_host='127.0.0.1';port=8787;mdns=$false;mdns_name='iclipboard-test';autostart=$false;notifications='off';download_dir=(Join-Path $taskDir 'incoming')}
$probe=[Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback,0);$probe.Start();$cfg.port=$probe.LocalEndpoint.Port;$probe.Stop()
$cfg | Add-Member -NotePropertyName notifications -NotePropertyValue 'off' -Force
$cfg.autostart=$false;$cfg.mdns=$false;$cfg|ConvertTo-Json -Depth 10|Set-Content -LiteralPath $configPath -Encoding UTF8
$exe=(Resolve-Path -LiteralPath $Executable).Path
$arguments=@('--background','--no-autostart','--config',('"{0}"' -f $configPath))
$process=$null
try{
 for($round=0;$round -lt 2;$round++){
  $process=Start-Process -FilePath $exe -ArgumentList $arguments -WindowStyle Hidden -PassThru -RedirectStandardError (Join-Path $taskDir ('stderr-'+$round+'.log'))
  $control=$null
  for($attempt=0;$attempt -lt 50;$attempt++){
   if($process.HasExited){throw 'La app terminó antes de estar lista'}
   if(Test-Path -LiteralPath ($configPath+'.control.json')){try{$control=Get-Content -LiteralPath ($configPath+'.control.json') -Raw|ConvertFrom-Json;break}catch{}}
   Start-Sleep -Milliseconds 200
  }
  if($null -eq $control){throw 'El control no arrancó'}
  $headers=@{Authorization='Bearer '+$control.secret};$base='http://127.0.0.1:'+$control.port
  $shown=$false
  for($attempt=0;$attempt -lt 10;$attempt++){try{$response=Invoke-WebRequest -UseBasicParsing -Method Post -Uri ($base+'/show') -Headers $headers -TimeoutSec 3;if($response.StatusCode -eq 204){$shown=$true;break}}catch{Start-Sleep -Milliseconds 200}}
  if(-not $shown){throw 'La ventana no respondió al abrir'}
  $response=Invoke-WebRequest -UseBasicParsing -Method Post -Uri ($base+'/quit') -Headers $headers -TimeoutSec 3
  if(-not $process.WaitForExit(12000)){throw 'Salir dejó el proceso vivo'}
  if(Test-Path -LiteralPath ($configPath+'.control.json')){throw 'Salir no limpió el control de instancia'}
 }
 Write-Output 'Salida y reapertura OK en dos ciclos: ventana responde, proceso termina y bloqueo/control quedan liberados.'
}finally{if($null -ne $process -and -not $process.HasExited){Stop-Process -Id $process.Id -Force}}

# Native tray regression using an isolated profile, without sending global mouse/keyboard input.
param([string]$Executable='bin\iClipboard.exe')
$ErrorActionPreference='Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
$taskDir=Join-Path (Get-Location) ('.cache\tray\'+[guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $taskDir|Out-Null
$env:USERPROFILE=$taskDir;$env:APPDATA=Join-Path $taskDir 'roaming';$env:LOCALAPPDATA=Join-Path $taskDir 'local'
New-Item -ItemType Directory -Force -Path $env:APPDATA,$env:LOCALAPPDATA|Out-Null
$configPath=Join-Path $taskDir 'config.json'
$cfg=[pscustomobject]@{language='es';version=1;listen_host='127.0.0.1';port=8787;mdns=$false;mdns_name='iclipboard-test';autostart=$false;notifications='off';download_dir=(Join-Path $taskDir 'incoming')}
$probe=[Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback,0);$probe.Start();$cfg.port=$probe.LocalEndpoint.Port;$probe.Stop()
$cfg | Add-Member -NotePropertyName notifications -NotePropertyValue 'off' -Force
$cfg.autostart=$false;$cfg.mdns=$false;$cfg|ConvertTo-Json -Depth 10|Set-Content -LiteralPath $configPath -Encoding UTF8
Add-Type @'
using System;
using System.Text;
using System.Runtime.InteropServices;
public static class TrayInspect {
 delegate bool EnumProc(IntPtr h, IntPtr p);
 [DllImport("user32.dll")] static extern bool EnumWindows(EnumProc f, IntPtr p);
 [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr h,StringBuilder s,int n);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] static extern int GetClassName(IntPtr h,StringBuilder s,int n);
 [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
 [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h,uint msg,IntPtr wp,IntPtr lp);
 public static IntPtr Find(int wanted,string text,bool byClass) {
  IntPtr result=IntPtr.Zero;
  EnumWindows((h,p)=>{uint pid;GetWindowThreadProcessId(h,out pid);if(pid!=(uint)wanted)return true;
   var s=new StringBuilder(512);if(byClass)GetClassName(h,s,s.Capacity);else GetWindowText(h,s,s.Capacity);
   if(s.ToString()!=text)return true;result=h;return false;
  },IntPtr.Zero);return result;
 }
}
'@
$exe=(Resolve-Path -LiteralPath $Executable).Path
$arguments=@('--background','--no-autostart','--config',('"{0}"' -f $configPath))
$process=$null
function Wait-Visible([IntPtr]$Handle,[bool]$Expected) {
 for($i=0;$i -lt 30;$i++){if([TrayInspect]::IsWindowVisible($Handle) -eq $Expected){return};Start-Sleep -Milliseconds 100}
 throw ('Unexpected window visibility: '+$Expected)
}
try{
 $process=Start-Process -FilePath $exe -ArgumentList $arguments -WindowStyle Hidden -PassThru -RedirectStandardError (Join-Path $taskDir 'stderr.log')
 $base='http://127.0.0.1:'+$cfg.port

$headers=@{}
 $ready=$false
 for($i=0;$i -lt 50;$i++){try{Invoke-RestMethod -Uri ($base+'/v1/health') -Headers $headers -TimeoutSec 1|Out-Null;$ready=$true;break}catch{Start-Sleep -Milliseconds 200}}
 if(-not $ready){throw 'Test server did not start'}
 # Fyne creates the native main window lazily when it is first shown.
 $control=Get-Content -LiteralPath ($configPath+'.control.json') -Raw|ConvertFrom-Json
 Invoke-WebRequest -UseBasicParsing -Method Post -Uri ('http://127.0.0.1:'+$control.port+'/show') -Headers @{Authorization='Bearer '+$control.secret} -TimeoutSec 3|Out-Null
 $main=[IntPtr]::Zero;$icon=[IntPtr]::Zero
 for($i=0;$i -lt 30;$i++){
  $main=[TrayInspect]::Find($process.Id,'iClipboard',$false)
  $icon=[TrayInspect]::Find($process.Id,'SystrayClass',$true)
  if($main -ne [IntPtr]::Zero -and $icon -ne [IntPtr]::Zero){break};Start-Sleep -Milliseconds 100
 }
 if($main -eq [IntPtr]::Zero -or $icon -eq [IntPtr]::Zero){throw 'Native app/tray windows were not created'}
 [TrayInspect]::PostMessage($main,0x10,[IntPtr]::Zero,[IntPtr]::Zero)|Out-Null
 Wait-Visible $main $false
 [TrayInspect]::PostMessage($icon,0x401,[IntPtr]::Zero,[IntPtr]0x205)|Out-Null
 $panel=[IntPtr]::Zero
 for($i=0;$i -lt 30;$i++){$panel=[TrayInspect]::Find($process.Id,('iClipboard-tray-'+$process.Id),$false);if($panel -ne [IntPtr]::Zero){break};Start-Sleep -Milliseconds 100}
 if($panel -eq [IntPtr]::Zero){throw 'Right click did not create the dark panel'}
 Wait-Visible $panel $true
 Start-Sleep -Milliseconds 300
 Wait-Visible $panel $true
 [TrayInspect]::PostMessage($icon,0x401,[IntPtr]::Zero,[IntPtr]0x202)|Out-Null
 Wait-Visible $main $true
 Wait-Visible $panel $false
 [TrayInspect]::PostMessage($main,0x10,[IntPtr]::Zero,[IntPtr]::Zero)|Out-Null
 Wait-Visible $main $false
 Invoke-RestMethod -Uri ($base+'/v1/health') -Headers $headers -TimeoutSec 2|Out-Null
 $reopen=Start-Process -FilePath $exe -ArgumentList $arguments -WindowStyle Hidden -PassThru
 if(-not $reopen.WaitForExit(7000)){Stop-Process -Id $reopen.Id -Force;throw 'Reopening created a second long-running process'}
 Wait-Visible $main $true
 $control=Get-Content -LiteralPath ($configPath+'.control.json') -Raw|ConvertFrom-Json
 Invoke-WebRequest -UseBasicParsing -Method Post -Uri ('http://127.0.0.1:'+$control.port+'/quit') -Headers @{Authorization='Bearer '+$control.secret} -TimeoutSec 3|Out-Null
 if(-not $process.WaitForExit(12000)){throw 'Quit left the process alive'}
 Write-Output 'Bandeja OK: clic derecho abre panel, clic izquierdo abre ventana, X mantiene HTTP, doble lanzamiento recupera ventana y Salir termina el proceso.'
}finally{if($null -ne $process -and -not $process.HasExited){Stop-Process -Id $process.Id -Force}}

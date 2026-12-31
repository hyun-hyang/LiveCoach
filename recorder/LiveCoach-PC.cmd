@echo off
setlocal
cd /d "%~dp0"
if not exist LiveCoach13.exe (
  echo Extract the entire ZIP before running this file.
  pause
  exit /b 1
)
set "LIVECOACH_SERVER=https://livecoach.example.invalid"
powershell.exe -NoProfile -Command "$ErrorActionPreference='Stop'; [Net.ServicePointManager]::SecurityProtocol=[Net.SecurityProtocolType]::Tls12; $code=[Net.NetworkCredential]::new('',(Read-Host 'LiveCoach 10-digit code' -AsSecureString)).Password; if($code -notmatch '^[0-9]{10}$'){throw 'Enter the same 10 digits you used for the download'}; try { $token=Invoke-RestMethod -Method Post -Uri ($env:LIVECOACH_SERVER+'/pc/start') -Body @{code=$code} -ContentType 'application/x-www-form-urlencoded' -MaximumRedirection 0 -TimeoutSec 30 } catch {throw 'Connection failed. Get a new code on your phone and retry.'}; if($token -notmatch '^[a-f0-9]{64}$'){throw 'Invalid connection'}; $env:LIVECOACH_UPLOAD=$token; Write-Host 'Connected for 8 hours. Original recordings and stats will be sent to your Mac after each match. Wait for upload before Ctrl+C.'; & .\LiveCoach13.exe --auto"
pause

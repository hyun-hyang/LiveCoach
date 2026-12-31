@echo off
setlocal
cd /d "%~dp0"
powershell.exe -NoProfile -Command "$ErrorActionPreference='Stop'; $url=(Read-Host 'Mac HTTPS URL').Trim().TrimEnd('/'); if($url -notmatch '^https://[a-zA-Z0-9.-]+(:[0-9]+)?$'){throw 'Expected https://host'}; $env:LIVECOACH_SERVER=$url; $env:LIVECOACH_UPLOAD=[Net.NetworkCredential]::new('',(Read-Host 'Upload key' -AsSecureString)).Password; if($env:LIVECOACH_UPLOAD.Length -lt 24){throw 'Invalid upload key'}; Write-Host 'After each game the original videos and stats will be sent to your Mac for analysis. Ctrl+C stops the recorder.'; & .\LiveCoach13.exe --auto"
pause

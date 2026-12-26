@echo off
setlocal
set "LC_SOURCE=%~dp0LiveCoach13.exe"
powershell.exe -NoProfile -NonInteractive -Command ^
 "$ErrorActionPreference='Stop';" ^
 "$name='LiveCoach '+(-join [char[]](51088,46041,32,45433,54868));" ^
 "$desktop=[Environment]::GetFolderPath('DesktopDirectory');" ^
 "$path=Join-Path $desktop ($name+'.lnk');" ^
 "$dir=Join-Path $env:LOCALAPPDATA 'LiveCoach\Recorder';" ^
 "$exe=Join-Path $dir 'LiveCoach13.exe';" ^
 "$shell=New-Object -ComObject WScript.Shell; $link=$shell.CreateShortcut($path);" ^
 "if((Test-Path -LiteralPath $path) -and (($link.TargetPath -ne $exe -and $link.TargetPath -ne (Join-Path $dir 'LiveCoach11.exe')) -or $link.Arguments -ne '--auto')){throw 'Shortcut name already in use. No changes made.'};" ^
 "[void][IO.Directory]::CreateDirectory($dir); [IO.File]::Copy($env:LC_SOURCE,$exe,$true);" ^
 "$link.TargetPath=$exe; $link.Arguments='--auto'; $link.WorkingDirectory=$dir; $link.WindowStyle=7; $link.Save();" ^
 "$check=$shell.CreateShortcut($path); if($check.TargetPath -ne $exe -or $check.Arguments -ne '--auto'){throw 'Shortcut verification failed'};" ^
 "Write-Host 'LiveCoach installed.' $path"
if errorlevel 1 (
 echo Operation failed.
 pause
 exit /b 1
)
pause

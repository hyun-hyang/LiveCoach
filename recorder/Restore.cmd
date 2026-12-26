@echo off
setlocal
powershell.exe -NoProfile -NonInteractive -Command ^
 "$ErrorActionPreference='Stop';" ^
 "$name=-join [char[]](0xB864,32,0xAC8C,0xC784,32,0xBAA8,0xB4DC);" ^
 "$desktop=[Environment]::GetFolderPath('DesktopDirectory');" ^
 "$path=Join-Path $desktop ($name+'.lnk');" ^
 "$dir=Join-Path $env:LOCALAPPDATA 'LiveCoach\GameMode';" ^
 "$exe=Join-Path $dir 'LiveCoach11.exe'; $backup=Join-Path $dir 'Original.lnk';" ^
 "$shell=New-Object -ComObject WScript.Shell;" ^
 "if(!(Test-Path -LiteralPath $path -PathType Leaf)){throw ('Shortcut not found: '+$path)};" ^
 "$old=$shell.CreateShortcut($path); $installed=($old.TargetPath -eq $exe -and $old.Arguments -eq '--game-mode');" ^
 "if(!$installed){throw 'Shortcut changed. Restore cancelled.'}; [IO.File]::Copy($backup,$path,$true); Write-Host 'Original shortcut restored.'; exit 0"
if errorlevel 1 (
 echo Operation failed.
 pause
 exit /b 1
)
pause

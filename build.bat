@echo off
chcp 65001 >nul
cd /d "%~dp0"
title Сборка AimTrainer

where go >nul 2>nul
if errorlevel 1 (
    echo Go не найден. Установите Go 1.24 или новее: https://go.dev/dl/
    pause
    exit /b 1
)

set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0

echo Сборка AimTrainer.exe ...
go build -trimpath -ldflags "-H=windowsgui -s -w" -o AimTrainer.exe .
if errorlevel 1 (
    echo.
    echo ОШИБКА СБОРКИ. Текст ошибки выше.
    pause
    exit /b 1
)

echo.
echo Готово: %~dp0AimTrainer.exe
pause

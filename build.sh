#!/bin/sh
# Сборка AimTrainer.exe (нужен только Go 1.24+, внешних зависимостей нет)
set -e
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -s -w" -o AimTrainer.exe .

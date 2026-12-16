# AimTrainer

[![CI](https://github.com/YOUR_NAME/aimtrainer/actions/workflows/ci.yml/badge.svg)](https://github.com/YOUR_NAME/aimtrainer/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**Русский** · [English](#english)

Аим-тренер для Windows на чистом Go. Один `.exe` около 2 МБ, **без внешних зависимостей**: окно, отрисовка, звук и ввод сделаны напрямую через WinAPI (`user32`, `gdi32`, `gdiplus`, `winmm`) без cgo.

<!-- Положите сюда скриншот или GIF: docs/screenshot.png -->
![Скриншот](docs/screenshot.png)

## Возможности

- 6 упражнений и комплексная разминка:
  | Упражнение | Что тренирует | Результат |
  |---|---|---|
  | Гридшот | быстрые клики по сетке 3×3 | попадания и точность за 30/60/120 с |
  | Флики | резкие переводы прицела | среднее время до попадания |
  | Трекинг | удержание движущейся цели | % времени на цели |
  | Микро | мелкие доводки | попадания за 30/60/120 с |
  | Реакция | скорость реакции | среднее из 5 попыток |
  | Линия голов | горизонтальные флики | среднее время до попадания |
  | Разминка | всё вместе, около 2 минут | рекорды каждого упражнения |
- Рекорды, история последних 10 попыток, график, среднее и динамика («последние попытки на 12% лучше первых»).
- Карта кликов после раунда: где были попадания и промахи.
- Серия дней тренировок.
- Настройки: размер и цвет целей, 4 вида прицела, 4 звука попадания, полный экран (F11).
- Поддержка высокого DPI, двойная буферизация, сглаживание через GDI+.
- Данные хранятся в `%APPDATA%\AimTrainer\data.json`, запись атомарная (через временный файл).

## Управление

| Клавиша | Действие |
|---|---|
| `Пробел` / `Enter` | старт |
| `↑` / `↓` | выбор упражнения |
| `R` | начать раунд заново |
| `Esc` | остановить (результат не сохраняется) |
| `F11` | полный экран |

Если окно теряет фокус во время раунда, он прерывается и не засчитывается.

## Скачать

Готовый `AimTrainer.exe` — в разделе [Releases](../../releases). Файл не подписан цифровой подписью, поэтому Windows SmartScreen или антивирус могут предупредить о неизвестном издателе. Исходники открыты, можно собрать самому.

## Сборка

Нужен Go 1.24+. Внешних пакетов нет.

```sh
# Windows
build.bat

# Linux / macOS (кросс-компиляция)
./build.sh
```

Тесты логики (не требуют Windows):

```sh
go test ./...
```

## Устройство проекта

```
game.go            логика упражнений: сессия, цели, подсчёт результата (без UI)
store.go           настройки, рекорды, история, серия дней (JSON)
sound.go           синтез звуков попадания (WAV в памяти)
winapi_windows.go  объявления WinAPI, константы, структуры
app_windows.go     состояние приложения, жизненный цикл упражнения
window_windows.go  окно, полный экран, ограничение курсора, оконная процедура
input_windows.go   мышь и клавиатура
render_windows.go  примитивы отрисовки (GDI/GDI+), двойная буферизация
ui_windows.go      экраны: боковая панель, статистика, поле, прицел
sound_windows.go   воспроизведение через PlaySound
demo_windows.go    демо-бот для записи GIF (запуск с --demo): ядро в demo.go, курсор в demo_windows.go
```

Основные решения:

- **Логика отделена от UI.** `game.go` и `store.go` ничего не знают о Windows, поэтому покрыты тестами и запускаются в CI на Linux. Генератор случайных чисел принимает seed, и сессии воспроизводимы.
- **Без зависимостей.** Все вызовы WinAPI идут через `syscall.NewLazyDLL`, cgo не нужен, кросс-компиляция с любой ОС работает одной командой.
- **Цикл по таймеру 10 мс** (`SetTimer` + `timeBeginPeriod(1)`); рисуется в off-screen bitmap и выводится одним `BitBlt`, мерцания нет.
- **Изоляция паники.** Оконная процедура ловит `panic`, снимает ограничение курсора и показывает сообщение, чтобы курсор не остался «запертым».

## Демо-режим

`AimTrainer.exe --demo` запускает программу с ботом: после нажатия «Старт» он сам двигает курсор и стреляет. Режим нужен для записи ровных демонстраций (GIF в этом README записан именно так). Рекорды в нём пишутся во временный файл и настоящую статистику не затрагивают.

## Автор

Telegram: https://t.me/ISKDRNV

## Лицензия

[MIT](LICENSE)

---

## English

A Windows aim trainer written in pure Go. A single ~2 MB `.exe` with **zero third-party dependencies**: the window, rendering, audio and input are implemented directly on top of the WinAPI (`user32`, `gdi32`, `gdiplus`, `winmm`), no cgo.

### Features

- 6 drills plus a ~2 minute warm-up: Gridshot, Flick, Tracking, Micro, Reaction, Headline line.
- Personal records, last-10 history, chart, average and trend.
- Post-round click map (hits vs. misses) and a daily training streak.
- Customisable targets (size, colour), 4 crosshairs, 4 hit sounds, fullscreen (F11), HiDPI aware.
- Data is stored in `%APPDATA%\AimTrainer\data.json` with atomic writes.

### Controls

`Space`/`Enter` start · `↑`/`↓` choose drill · `R` restart round · `Esc` abort (result is not saved) · `F11` fullscreen.

### Download

Prebuilt `AimTrainer.exe` is on the [Releases](../../releases) page. It is not code-signed, so SmartScreen or your antivirus may warn about an unknown publisher; the source is open, you can build it yourself.

### Build

Go 1.24+ is required, nothing else.

```sh
build.bat        # on Windows
./build.sh       # cross-compile from Linux/macOS
go test ./...    # game logic tests (run anywhere)
```

### Design notes

- Game logic (`game.go`) and persistence (`store.go`) are platform-independent and unit-tested; the UI layer is split into `*_windows.go` files by responsibility.
- Sessions take an explicit RNG seed, so they are reproducible in tests.
- Rendering is double-buffered (off-screen bitmap + one `BitBlt`), anti-aliased circles via GDI+.
- The window procedure recovers from panics and always releases the cursor clip.

### Demo mode

`AimTrainer.exe --demo` starts the app with a bot that moves the cursor and shoots by itself, useful for recording clean demos (the GIF above was recorded this way). Records go to a temp file, your real stats are untouched.

### License

MIT

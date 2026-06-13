# Go-app-gui

A small **cross-platform desktop GUI** written in Go using the
[Fyne](https://fyne.io) toolkit — proof that yes, a Go app can have a graphical
interface. It opens a window with a live counter and **+ / − / Reset** buttons.

## Project layout

| Path                 | Purpose                                                        |
|----------------------|---------------------------------------------------------------|
| `main.go`            | Fyne app: window, label, and buttons.                         |
| `counter/counter.go` | Pure-Go counter logic (no GUI imports) — easy to unit-test.   |
| `counter/*_test.go`  | Headless tests for the counter logic.                         |

## Prerequisites

- Go 1.24+ with CGo enabled (`CGO_ENABLED=1`, the default) and a C compiler.
- Fyne's GLFW driver needs OpenGL/X11 development headers. On Debian/Ubuntu:

  ```sh
  sudo apt-get install -y gcc libgl1-mesa-dev xorg-dev
  ```

  macOS needs Xcode command-line tools (`xcode-select --install`); Windows needs
  a gcc such as TDM-GCC or MSYS2. See the
  [Fyne getting-started guide](https://docs.fyne.io/started/) for details.

## Run

```sh
go run .
```

A "Go GUI Counter" window opens. Click **+** / **−** to change the count and
**Reset** to return to zero.

## Build a standalone binary

```sh
go build -o go-app-gui .
./go-app-gui
```

## Test

The counter logic has no GUI dependency, so it tests without a display:

```sh
go test ./counter/...
go vet ./...
```

On a headless machine (CI, container) you can still launch the GUI under a
virtual display:

```sh
sudo apt-get install -y xvfb
xvfb-run -a go run .
```

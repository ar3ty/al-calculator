# AL2 Resource Calculator

A desktop resource calculator for Assembly Line 2, built with [Wails](https://wails.io) (Go + Vue + TypeScript).

## Prerequisites

- Go 1.21+
- Node.js 18+
- Wails CLI:
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```

### Linux (Ubuntu 24.04+)

Ubuntu 24.04 dropped `libwebkit2gtk-4.0-dev`. Install the newer version instead:

```bash
sudo apt install libwebkit2gtk-4.1-dev
```

Verify everything is in order:
```bash
wails doctor
```

## Development

```bash
wails dev -tags webkit2_41
```

Hot-reloads both the Go backend and Vue frontend on save.

## Build

```bash
wails build -tags webkit2_41
```

Output binary is placed in `build/bin/`.

## Project Structure

```
.
├── app.go          # Go backend — calculation logic, bound methods
├── main.go         # Entry point
├── frontend/       # Vue + TypeScript frontend
│   └── src/
└── wailsjs/        # Auto-generated TS bindings (do not edit)
```
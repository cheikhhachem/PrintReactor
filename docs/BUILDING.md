# Building PrintReactor

## Prerequisites
- Go 1.20+
- Node.js 18+
- pnpm

## Platform-Specific Requirements

### Windows
- MinGW-w64 (for CGO)

### macOS
- Xcode Command Line Tools

### Linux
- gcc
- libgtk-3-dev
- libwebkit2gtk-4.0-dev

## Build Steps

```bash
# Install Wails
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Clone and build
git clone https://github.com/yourusername/PrintReactor.git
cd PrintReactor
wails build

# Output in build/bin/
```

## Development

```bash
# Run dev server
wails dev

# Frontend only
cd frontend
pnpm dev
```

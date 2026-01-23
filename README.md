# Speed Reader (sr)

A terminal-based speed reading application that displays text word-by-word with Optical Recognition Point (ORP) highlighting.

**Platform Support:** Linux and macOS only.

## Features

- Customizable reading speed (default: 300 WPM)
- ORP highlighting for faster reading
- Smart pausing at punctuation marks
- Pause/Resume with spacebar
- Time-limited reading sessions
- Read from file or stdin

## Installation

### From Release

Download the latest release from [releases page](https://github.com/kskitek/sr/releases).

### From Source

```bash
go install github.com/kskitek/sr@latest
```

## Usage

```bash
# Read from file
sr -f sample.txt

# Read from stdin
cat sample.txt | sr
echo "Hello world" | sr

# Custom speed
sr -f sample.txt -w 400

# With time limit
sr -f sample.txt -t 5m
```

## Controls

- **Space**: Pause/Resume
- **Q** or **Ctrl+C**: Quit

## Options

```
-file, -f string    Input file path
-wpm, -w int        Words per minute (default: 300)
-time, -t string    Time limit (e.g., 5m, 30s, 1h)
```

## Development

### Build

```bash
go build -o sr
```

### Test

```bash
go test ./...
```

### Lint

Install golangci-lint:
```bash
# Binary installation (recommended)
curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin

# Or via go install
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

Run linter:
```bash
golangci-lint run
```

### Creating Releases

Tag and push to trigger automated release:
```bash
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```

## License

MIT License - see [LICENSE](LICENSE) file for details.

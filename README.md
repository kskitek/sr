# Speed Reader CLI

A terminal-based speed reading application written in Go that displays text word-by-word with Optical Recognition Point (ORP) highlighting.

**Platform Support:** Linux and macOS only. Windows is not supported due to terminal control requirements (`/dev/tty`).

## Features

- **Customizable reading speed**: Set words per minute (default: 300 WPM)
- **ORP highlighting**: Highlights the optimal recognition point in each word for faster reading
- **Smart pausing**: Automatically pauses longer at punctuation marks (.,;:?!)
- **Pause/Resume**: Press spacebar to pause and resume reading
- **Time-limited sessions**: Set an optional time limit to automatically pause after a specified duration
- **Focus time**: Provides initial focus time before starting and after pauses
- **Centered display**: Words appear in the center of your terminal
- **Multiple input methods**: Read from file or stdin

## Installation

### From Release (Recommended)

Download the latest release for your platform from the [releases page](https://github.com/kskitek/sr/releases).

### From Source

```bash
go build -o speedreader
```

## Usage

### Read from a file
```bash
./speedreader -file sample.txt
./speedreader -f sample.txt        # short version
```

### Read from stdin (pipe)
```bash
cat sample.txt | ./speedreader
echo "Hello world" | ./speedreader
```

**Note**: When piping input, the application automatically uses `/dev/tty` for keyboard controls, so pause/resume functionality works seamlessly.

### Custom reading speed
```bash
./speedreader -file sample.txt -wpm 400
./speedreader -f sample.txt -w 400  # short version
```

### With time limit
```bash
./speedreader -file sample.txt -time 5m
./speedreader -f sample.txt -t 30s  # short version
```

## Controls

- **Space**: Pause/Resume reading (also resumes after time limit is reached)
- **Q** or **Ctrl+C**: Quit the application

## How it works

### Optical Recognition Point (ORP)
The ORP is the optimal letter in a word where your eye should fixate for fastest recognition. The application highlights this character in red and centers it on the screen. ORP position varies by word length:
- 1-2 chars: 1st character
- 3-5 chars: 2nd character
- 6-9 chars: 3rd character
- 10-13 chars: 4th character
- 14+ chars: 5th character

### Smart Pausing
Words ending with punctuation (.,;:?!) display for 2x the normal duration, allowing natural reading rhythm and comprehension.

### Focus Time
A 1.5-second focus period is provided at the start and after each pause to help you prepare and focus on the reading.

## Options

```
-file, -f string
    Input file path (optional, uses stdin if not provided)
-wpm, -w int
    Words per minute (default: 300)
-time, -t string
    Time limit for reading session (e.g., 5m, 30s, 1h)
```

## Examples

```bash
# Read at 250 WPM
./speedreader -file book.txt -wpm 250
./speedreader -f book.txt -w 250      # short version

# Read from multiple files
cat chapter1.txt chapter2.txt | ./speedreader -wpm 350
cat chapter1.txt chapter2.txt | ./speedreader -w 350   # short version

# Read faster
./speedreader -file article.txt -wpm 500
./speedreader -f article.txt -w 500   # short version

# 5-minute reading session at 400 WPM
./speedreader -file article.txt -wpm 400 -time 5m
./speedreader -f article.txt -w 400 -t 5m   # short version

# 30-second speed reading practice
echo "Quick practice text here" | ./speedreader -w 500 -t 30s

# Read with 10-minute time limit from stdin
cat longbook.txt | ./speedreader -time 10m
```

## Development

### Building

```bash
go build -o speedreader
```

### Creating a Release

Releases are automated using GoReleaser and GitHub Actions. To create a new release:

1. Tag a new version:
   ```bash
   git tag -a v0.1.0 -m "Release v0.1.0"
   git push origin v0.1.0
   ```

2. GitHub Actions will automatically:
   - Build binaries for Linux and macOS (amd64 and arm64)
   - Create release archives with checksums
   - Publish the release on GitHub

### Testing GoReleaser Locally

Install GoReleaser:
```bash
go install github.com/goreleaser/goreleaser/v2@latest
```

Test the build without publishing:
```bash
goreleaser release --snapshot --clean
```

## License

MIT License - see [LICENSE](LICENSE) file for details.

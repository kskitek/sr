package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode"

	"golang.org/x/term"
)

const (
	defaultWPM           = 300
	initialFocusTime     = 1500 * time.Millisecond
	pauseMultiplier      = 2.0
	blankLinePauseMillis = 800
)

type Config struct {
	wpm       int
	filePath  string
	input     io.Reader
	timeLimit time.Duration
}

type Word struct {
	text              string
	pauseAfterBlankLine bool
}

func main() {
	config := parseFlags()

	words, err := readWords(config.input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	if len(words) == 0 {
		fmt.Fprintln(os.Stderr, "No words to display")
		os.Exit(1)
	}

	if err := runSpeedReader(words, config.wpm, config.timeLimit); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func parseFlags() *Config {
	var wpm int
	var filePath string
	var timeLimitStr string

	// Define both short and long versions
	flag.IntVar(&wpm, "wpm", defaultWPM, "Words per minute")
	flag.IntVar(&wpm, "w", defaultWPM, "Words per minute (shorthand)")

	flag.StringVar(&filePath, "file", "", "Input file path (optional, uses stdin if not provided)")
	flag.StringVar(&filePath, "f", "", "Input file path (shorthand)")

	flag.StringVar(&timeLimitStr, "time", "", "Time limit for reading session (e.g., 5m, 30s, 1h)")
	flag.StringVar(&timeLimitStr, "t", "", "Time limit for reading session (shorthand)")

	flag.Parse()

	// Parse time limit
	var timeLimit time.Duration
	if timeLimitStr != "" {
		parsedDuration, err := time.ParseDuration(timeLimitStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing time limit: %v\n", err)
			os.Exit(1)
		}
		if parsedDuration <= 0 {
			fmt.Fprintf(os.Stderr, "Error: time limit must be positive\n")
			os.Exit(1)
		}
		timeLimit = parsedDuration
	}

	config := &Config{
		wpm:       wpm,
		filePath:  filePath,
		timeLimit: timeLimit,
	}

	if filePath != "" {
		file, err := os.Open(filePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
			os.Exit(1)
		}
		config.input = file
	} else {
		config.input = os.Stdin
	}

	return config
}

func readWords(r io.Reader) ([]Word, error) {
	scanner := bufio.NewScanner(r)
	var words []Word
	var lastLineWords []Word
	sawBlankLine := false

	for scanner.Scan() {
		line := scanner.Text()
		trimmedLine := strings.TrimSpace(line)

		// Check if current line is blank
		if trimmedLine == "" {
			// Mark that we saw a blank line
			sawBlankLine = true
		} else {
			// Split line into words
			lineWords := strings.Fields(trimmedLine)

			// If we saw a blank line before this non-blank line,
			// mark the last word from the previous line for pause
			if sawBlankLine && len(lastLineWords) > 0 {
				lastLineWords[len(lastLineWords)-1].pauseAfterBlankLine = true
			}

			// Append previous line words if any
			words = append(words, lastLineWords...)

			// Convert current line words to Word structs
			lastLineWords = make([]Word, len(lineWords))
			for i, word := range lineWords {
				lastLineWords[i] = Word{text: word, pauseAfterBlankLine: false}
			}

			sawBlankLine = false
		}
	}

	// Don't forget to append the last line
	if len(lastLineWords) > 0 {
		words = append(words, lastLineWords...)
	}

	return words, scanner.Err()
}

func runSpeedReader(words []Word, wpm int, timeLimit time.Duration) error {
	// Open /dev/tty for terminal control (works with stdin pipes)
	tty, err := os.Open("/dev/tty")
	if err != nil {
		return fmt.Errorf("failed to open /dev/tty: %w", err)
	}
	defer func() {
		if err := tty.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close tty: %v\n", err)
		}
	}()

	oldState, err := term.MakeRaw(int(tty.Fd()))
	if err != nil {
		return fmt.Errorf("failed to set terminal to raw mode: %w", err)
	}
	defer func() {
		if err := term.Restore(int(tty.Fd()), oldState); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to restore terminal: %v\n", err)
		}
	}()

	baseDelay := time.Duration(60000/wpm) * time.Millisecond

	// Channel for keyboard input
	keyPress := make(chan byte)
	go readKeyboard(keyPress, tty)

	// Time limit goroutine
	var timeLimitExpired chan struct{}
	if timeLimit > 0 {
		timeLimitExpired = make(chan struct{})
		go func() {
			time.Sleep(timeLimit)
			close(timeLimitExpired)
		}()
	}

	// Clear screen and hide cursor
	fmt.Print("\033[2J\033[?25l")
	defer fmt.Print("\033[?25h") // Show cursor on exit

	showInitialFocus := true

	for i := 0; i < len(words); i++ {
		wordData := words[i]
		word := wordData.text

		if showInitialFocus {
			displayWord(word, true, tty)
			time.Sleep(initialFocusTime)
			showInitialFocus = false
		}

		displayWord(word, false, tty)

		delay := calculateDelay(word, baseDelay)

		// Add extra pause if this word is followed by a blank line
		if wordData.pauseAfterBlankLine {
			delay += blankLinePauseMillis * time.Millisecond
		}

		// Wait for delay, pause, or time limit
		timer := time.NewTimer(delay)

		if timeLimitExpired != nil {
			select {
			case <-timer.C:
				// Continue to next word
			case key := <-keyPress:
				timer.Stop()
				if key == ' ' {
					// Show pause indicator
					displayPaused(tty)
					// Wait for unpause
					for {
						key := <-keyPress
						if key == ' ' {
							showInitialFocus = true
							break
						} else if key == 'q' || key == 3 { // q or Ctrl+C
							return nil
						}
					}
					// Redisplay current word after unpause
					i--
					continue
				} else if key == 'q' || key == 3 { // q or Ctrl+C
					return nil
				}
			case <-timeLimitExpired:
				timer.Stop()
				// Show time limit pause indicator
				displayTimeLimitPaused(tty)
				// Wait for unpause
				for {
					key := <-keyPress
					if key == ' ' {
						showInitialFocus = true
						break
					} else if key == 'q' || key == 3 { // q or Ctrl+C
						return nil
					}
				}
				// Restart time limit timer
				timeLimitExpired = make(chan struct{})
				go func(ch chan struct{}) {
					time.Sleep(timeLimit)
					close(ch)
				}(timeLimitExpired)
				// Redisplay current word after unpause
				i--
				continue
			}
		} else {
			select {
			case <-timer.C:
				// Continue to next word
			case key := <-keyPress:
				timer.Stop()
				if key == ' ' {
					// Show pause indicator
					displayPaused(tty)
					// Wait for unpause
					for {
						key := <-keyPress
						if key == ' ' {
							showInitialFocus = true
							break
						} else if key == 'q' || key == 3 { // q or Ctrl+C
							return nil
						}
					}
					// Redisplay current word after unpause
					i--
					continue
				} else if key == 'q' || key == 3 { // q or Ctrl+C
					return nil
				}
			}
		}
	}

	// Clear screen at end
	fmt.Print("\033[2J\033[H")
	fmt.Println("Reading complete!")

	return nil
}

func readKeyboard(keyPress chan byte, tty *os.File) {
	buf := make([]byte, 1)
	for {
		n, err := tty.Read(buf)
		if err != nil {
			return
		}
		if n > 0 {
			keyPress <- buf[0]
		}
	}
}

func calculateDelay(word string, baseDelay time.Duration) time.Duration {
	// Check if word ends with punctuation that requires extra pause
	if len(word) == 0 {
		return baseDelay
	}

	lastChar := rune(word[len(word)-1])
	if isPausePunctuation(lastChar) {
		return time.Duration(float64(baseDelay) * pauseMultiplier)
	}

	return baseDelay
}

func isPausePunctuation(r rune) bool {
	return r == ',' || r == '.' || r == ';' || r == ':' || r == '?' || r == '!'
}

func displayWord(word string, isFocusTime bool, tty *os.File) {
	width, height, err := term.GetSize(int(tty.Fd()))
	if err != nil {
		width = 80
		height = 24
	}

	orp := calculateORP(word)

	// Clear screen and move cursor to center
	fmt.Print("\033[2J")

	// Calculate vertical center
	row := height / 2

	// Calculate horizontal position
	// We want the ORP character to be at the center of the screen
	col := (width / 2) - orp

	if col < 0 {
		col = 0
	}

	// Move cursor to position
	fmt.Printf("\033[%d;%dH", row, col)

	// Display word with ORP highlighted
	for i, char := range word {
		if i == orp {
			// Highlight ORP character with bold and color
			fmt.Printf("\033[1;31m%c\033[0m", char)
		} else {
			fmt.Printf("%c", char)
		}
	}

	fmt.Print("\033[H") // Move cursor to top-left
}

func displayPaused(tty *os.File) {
	width, height, err := term.GetSize(int(tty.Fd()))
	if err != nil {
		width = 80
		height = 24
	}

	fmt.Print("\033[2J")
	row := height / 2
	pauseText := "PAUSED - Press space to continue, q to quit"
	col := (width / 2) - (len(pauseText) / 2)
	if col < 0 {
		col = 0
	}

	fmt.Printf("\033[%d;%dH", row, col)
	fmt.Print("\033[1;33m" + pauseText + "\033[0m")
	fmt.Print("\033[H")
}

func displayTimeLimitPaused(tty *os.File) {
	width, height, err := term.GetSize(int(tty.Fd()))
	if err != nil {
		width = 80
		height = 24
	}

	fmt.Print("\033[2J")
	row := height / 2
	pauseText := "TIME LIMIT REACHED - Press space to continue, q to quit"
	col := (width / 2) - (len(pauseText) / 2)
	if col < 0 {
		col = 0
	}

	fmt.Printf("\033[%d;%dH", row, col)
	fmt.Print("\033[1;33m" + pauseText + "\033[0m")
	fmt.Print("\033[H")
}

func calculateORP(word string) int {
	// Remove punctuation from the end for ORP calculation
	cleanWord := strings.TrimRightFunc(word, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})

	length := len([]rune(cleanWord))
	if length == 0 {
		return 0
	}

	// ORP formula: typically around 1/3 into the word (slightly left of center)
	// For words 1-2 chars: first char
	// For words 3-5 chars: second char
	// For words 6-9 chars: third char
	// For words 10-13 chars: fourth char
	// For longer words: fifth char
	switch {
	case length <= 2:
		return 0
	case length <= 5:
		return 1
	case length <= 9:
		return 2
	case length <= 13:
		return 3
	default:
		return 4
	}
}

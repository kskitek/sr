package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
	lineNumber        int
}

func main() {
	config := parseFlags()

	// Load bookmarks
	bookmarkStore, err := LoadBookmarks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load bookmarks: %v\n", err)
		bookmarkStore = make(BookmarkStore)
	}

	// Load daily statistics
	statsStore, err := LoadStats()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load statistics: %v\n", err)
		statsStore = make(StatsStore)
	}

	words, err := readWords(config.input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	if len(words) == 0 {
		fmt.Fprintln(os.Stderr, "No words to display")
		os.Exit(1)
	}

	// Get bookmark if file was specified
	var startIndex int
	if config.filePath != "" {
		absPath, _ := filepath.Abs(config.filePath)
		if lastLine, exists := GetBookmark(bookmarkStore, absPath); exists {
			// Resume 5 lines before bookmark, but not before line 1
			resumeLine := lastLine - 5
			if resumeLine < 1 {
				resumeLine = 1
			}

			// Find first word on or after resumeLine
			for i, word := range words {
				if word.lineNumber >= resumeLine {
					startIndex = i
					break
				}
			}
		}
	}

	if err := runSpeedReader(words, config, bookmarkStore, statsStore, startIndex); err != nil {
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
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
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
				lastLineWords[i] = Word{
					text:              word,
					pauseAfterBlankLine: false,
					lineNumber:        lineNumber,
				}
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

func runSpeedReader(words []Word, config *Config, bookmarkStore BookmarkStore, statsStore StatsStore, startIndex int) error {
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

	// Initialize session statistics
	stats := InitializeSession(startIndex)

	// Track last read word index for saving stats on exit
	lastReadIndex := startIndex

	// Defer saving stats on exit
	defer func() {
		// End any active pause before saving
		stats.EndPause()
		if err := SaveSessionStats(statsStore, stats, lastReadIndex); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Could not save statistics: %v\n", err)
		}
	}()

	baseDelay := time.Duration(60000/config.wpm) * time.Millisecond

	// Channel for keyboard input
	keyPress := make(chan byte)
	go readKeyboard(keyPress, tty)

	// Time limit goroutine
	var timeLimitExpired chan struct{}
	if config.timeLimit > 0 {
		timeLimitExpired = make(chan struct{})
		go func() {
			time.Sleep(config.timeLimit)
			close(timeLimitExpired)
		}()
	}

	// Clear screen and hide cursor
	fmt.Print("\033[2J\033[?25l")
	defer fmt.Print("\033[?25h") // Show cursor on exit

	showInitialFocus := true

	for i := startIndex; i < len(words); i++ {
		lastReadIndex = i // Track the last word we read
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
					stats.StartPause()
					displayPausedWithStats(tty, stats, i)
					// Wait for unpause
					for {
						key := <-keyPress
						if key == ' ' {
							stats.EndPause()
							showInitialFocus = true
							break
						} else if key == 'b' {
							// Save bookmark
							if config.filePath != "" && i < len(words) {
								absPath, _ := filepath.Abs(config.filePath)
								currentLine := words[i].lineNumber
								if err := UpdateBookmark(bookmarkStore, absPath, currentLine); err != nil {
									displayBookmarkError(tty, err)
								} else if err := SaveBookmarks(bookmarkStore); err != nil {
									displayBookmarkError(tty, err)
								} else {
									displayBookmarkSaved(tty)
								}
								// Wait for key press to acknowledge
								<-keyPress
								displayPausedWithStats(tty, stats, i)
							}
						} else if key == 'q' || key == 3 { // q or Ctrl+C
							// Save bookmark before exit
							if config.filePath != "" && i < len(words) {
								absPath, _ := filepath.Abs(config.filePath)
								currentLine := words[i].lineNumber
								_ = UpdateBookmark(bookmarkStore, absPath, currentLine)
								_ = SaveBookmarks(bookmarkStore)
							}
							// Stats will be saved by deferred function
							return nil
						}
					}
					// Redisplay current word after unpause
					i--
					continue
				} else if key == 'b' {
					// Save bookmark and pause
					stats.StartPause()
					if config.filePath == "" {
						// Show error if no file (reading from stdin)
						displayBookmarkError(tty, fmt.Errorf("cannot bookmark stdin"))
						<-keyPress
						stats.EndPause()
					} else if i < len(words) {
						absPath, err := filepath.Abs(config.filePath)
						if err != nil {
							displayBookmarkError(tty, err)
							<-keyPress
							stats.EndPause()
						} else {
							currentLine := words[i].lineNumber
							if err := UpdateBookmark(bookmarkStore, absPath, currentLine); err != nil {
								displayBookmarkError(tty, err)
								<-keyPress
								stats.EndPause()
							} else if err := SaveBookmarks(bookmarkStore); err != nil {
								displayBookmarkError(tty, err)
								<-keyPress
								stats.EndPause()
							} else {
								displayBookmarkSaved(tty)
								// Wait for unpause
								for {
									key := <-keyPress
									if key == ' ' {
										stats.EndPause()
										showInitialFocus = true
										break
									} else if key == 'b' {
										// Allow saving bookmark again while paused
										currentLine := words[i].lineNumber
										if err := UpdateBookmark(bookmarkStore, absPath, currentLine); err != nil {
											displayBookmarkError(tty, err)
										} else if err := SaveBookmarks(bookmarkStore); err != nil {
											displayBookmarkError(tty, err)
										} else {
											displayBookmarkSaved(tty)
										}
										// Wait for key press to acknowledge
										<-keyPress
										displayBookmarkSaved(tty)
									} else if key == 'q' || key == 3 { // q or Ctrl+C
										// Stats will be saved by deferred function
										return nil
									}
								}
							}
						}
					}
					// Redisplay current word after unpause
					i--
					continue
				} else if key == 'q' || key == 3 { // q or Ctrl+C
					// Save bookmark before exit
					if config.filePath != "" && i < len(words) {
						absPath, _ := filepath.Abs(config.filePath)
						currentLine := words[i].lineNumber
						_ = UpdateBookmark(bookmarkStore, absPath, currentLine)
						_ = SaveBookmarks(bookmarkStore)
					}
					return nil
				}
			case <-timeLimitExpired:
				timer.Stop()
				// Show time limit pause indicator
				stats.StartPause()
				displayTimeLimitPausedWithStats(tty, stats, i)
				// Wait for unpause
				for {
					key := <-keyPress
					if key == ' ' {
						stats.EndPause()
						showInitialFocus = true
						break
					} else if key == 'b' {
						// Save bookmark
						if config.filePath != "" && i < len(words) {
							absPath, _ := filepath.Abs(config.filePath)
							currentLine := words[i].lineNumber
							if err := UpdateBookmark(bookmarkStore, absPath, currentLine); err != nil {
								displayBookmarkError(tty, err)
							} else if err := SaveBookmarks(bookmarkStore); err != nil {
								displayBookmarkError(tty, err)
							} else {
								displayBookmarkSaved(tty)
							}
							// Wait for key press to acknowledge
							<-keyPress
							displayTimeLimitPausedWithStats(tty, stats, i)
						}
					} else if key == 'q' || key == 3 { // q or Ctrl+C
						// Save bookmark before exit
						if config.filePath != "" && i < len(words) {
							absPath, _ := filepath.Abs(config.filePath)
							currentLine := words[i].lineNumber
							_ = UpdateBookmark(bookmarkStore, absPath, currentLine)
							_ = SaveBookmarks(bookmarkStore)
						}
						// Stats will be saved by deferred function
						return nil
					}
				}
				// Restart time limit timer
				timeLimitExpired = make(chan struct{})
				go func(ch chan struct{}) {
					time.Sleep(config.timeLimit)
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
					stats.StartPause()
					displayPausedWithStats(tty, stats, i)
					// Wait for unpause
					for {
						key := <-keyPress
						if key == ' ' {
							stats.EndPause()
							showInitialFocus = true
							break
						} else if key == 'b' {
							// Save bookmark
							if config.filePath != "" && i < len(words) {
								absPath, _ := filepath.Abs(config.filePath)
								currentLine := words[i].lineNumber
								if err := UpdateBookmark(bookmarkStore, absPath, currentLine); err != nil {
									displayBookmarkError(tty, err)
								} else if err := SaveBookmarks(bookmarkStore); err != nil {
									displayBookmarkError(tty, err)
								} else {
									displayBookmarkSaved(tty)
								}
								// Wait for key press to acknowledge
								<-keyPress
								displayPausedWithStats(tty, stats, i)
							}
						} else if key == 'q' || key == 3 { // q or Ctrl+C
							// Save bookmark before exit
							if config.filePath != "" && i < len(words) {
								absPath, _ := filepath.Abs(config.filePath)
								currentLine := words[i].lineNumber
								_ = UpdateBookmark(bookmarkStore, absPath, currentLine)
								_ = SaveBookmarks(bookmarkStore)
							}
							// Stats will be saved by deferred function
							return nil
						}
					}
					// Redisplay current word after unpause
					i--
					continue
				} else if key == 'b' {
					// Save bookmark and pause
					stats.StartPause()
					if config.filePath == "" {
						// Show error if no file (reading from stdin)
						displayBookmarkError(tty, fmt.Errorf("cannot bookmark stdin"))
						<-keyPress
						stats.EndPause()
					} else if i < len(words) {
						absPath, err := filepath.Abs(config.filePath)
						if err != nil {
							displayBookmarkError(tty, err)
							<-keyPress
							stats.EndPause()
						} else {
							currentLine := words[i].lineNumber
							if err := UpdateBookmark(bookmarkStore, absPath, currentLine); err != nil {
								displayBookmarkError(tty, err)
								<-keyPress
								stats.EndPause()
							} else if err := SaveBookmarks(bookmarkStore); err != nil {
								displayBookmarkError(tty, err)
								<-keyPress
								stats.EndPause()
							} else {
								displayBookmarkSaved(tty)
								// Wait for unpause
								for {
									key := <-keyPress
									if key == ' ' {
										stats.EndPause()
										showInitialFocus = true
										break
									} else if key == 'b' {
										// Allow saving bookmark again while paused
										currentLine := words[i].lineNumber
										if err := UpdateBookmark(bookmarkStore, absPath, currentLine); err != nil {
											displayBookmarkError(tty, err)
										} else if err := SaveBookmarks(bookmarkStore); err != nil {
											displayBookmarkError(tty, err)
										} else {
											displayBookmarkSaved(tty)
										}
										// Wait for key press to acknowledge
										<-keyPress
										displayBookmarkSaved(tty)
									} else if key == 'q' || key == 3 { // q or Ctrl+C
										// Stats will be saved by deferred function
										return nil
									}
								}
							}
						}
					}
					// Redisplay current word after unpause
					i--
					continue
				} else if key == 'q' || key == 3 { // q or Ctrl+C
					// Save bookmark before exit
					if config.filePath != "" && i < len(words) {
						absPath, _ := filepath.Abs(config.filePath)
						currentLine := words[i].lineNumber
						_ = UpdateBookmark(bookmarkStore, absPath, currentLine)
						_ = SaveBookmarks(bookmarkStore)
					}
					return nil
				}
			}
		}
	}

	// Clear screen at end
	fmt.Print("\033[2J\033[H")
	fmt.Println("Reading complete!")

	// Remove bookmark when file is completely read
	if config.filePath != "" {
		absPath, _ := filepath.Abs(config.filePath)
		_ = DeleteBookmark(bookmarkStore, absPath)
		_ = SaveBookmarks(bookmarkStore)
	}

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

func displayBookmarkSaved(tty *os.File) {
	width, height, err := term.GetSize(int(tty.Fd()))
	if err != nil {
		width = 80
		height = 24
	}

	fmt.Print("\033[2J")
	row := height / 2
	bookmarkText := "BOOKMARK SAVED - Press any key to continue"
	col := (width / 2) - (len(bookmarkText) / 2)
	if col < 0 {
		col = 0
	}

	fmt.Printf("\033[%d;%dH", row, col)
	fmt.Print("\033[1;32m" + bookmarkText + "\033[0m")
	fmt.Print("\033[H")
}

func displayBookmarkError(tty *os.File, err error) {
	width, height, e := term.GetSize(int(tty.Fd()))
	if e != nil {
		width = 80
		height = 24
	}

	fmt.Print("\033[2J")
	row := height / 2
	errorText := fmt.Sprintf("BOOKMARK ERROR: %v - Press any key to continue", err)
	col := (width / 2) - (len(errorText) / 2)
	if col < 0 {
		col = 0
	}

	fmt.Printf("\033[%d;%dH", row, col)
	fmt.Print("\033[1;31m" + errorText + "\033[0m")
	fmt.Print("\033[H")
}

func displayPausedWithStats(tty *os.File, stats *SessionStats, currentIndex int) {
	width, height, err := term.GetSize(int(tty.Fd()))
	if err != nil {
		width = 80
		height = 24
	}

	wordsRead, activeTime, effectiveWPM := CalculateSessionStats(stats, currentIndex, true)

	// Format time as human readable
	minutes := int(activeTime.Minutes())
	seconds := int(activeTime.Seconds()) % 60
	timeStr := fmt.Sprintf("%dm %ds", minutes, seconds)

	// Format WPM
	wpmStr := fmt.Sprintf("%.0f", effectiveWPM)
	if effectiveWPM < 1 {
		wpmStr = "-"
	}

	fmt.Print("\033[2J") // Clear screen

	row := height/2 - 3

	// Display statistics
	statsLines := []string{
		"--- Session Statistics ---",
		fmt.Sprintf("Words Read:     %d", wordsRead),
		fmt.Sprintf("Reading Time:   %s", timeStr),
		fmt.Sprintf("Effective WPM:  %s", wpmStr),
		"",
		"PAUSED",
		"space: continue  b: bookmark  q: quit",
	}

	for i, line := range statsLines {
		col := (width / 2) - (len(line) / 2)
		if col < 0 {
			col = 0
		}
		fmt.Printf("\033[%d;%dH", row+i, col)

		// Color coding
		if i == 0 || i == 5 {
			// Title and PAUSED in yellow
			fmt.Print("\033[1;33m" + line + "\033[0m")
		} else if i >= 1 && i <= 3 {
			// Stats in cyan
			fmt.Print("\033[36m" + line + "\033[0m")
		} else {
			fmt.Print(line)
		}
	}

	fmt.Print("\033[H") // Cursor to top-left
}

func displayTimeLimitPausedWithStats(tty *os.File, stats *SessionStats, currentIndex int) {
	width, height, err := term.GetSize(int(tty.Fd()))
	if err != nil {
		width = 80
		height = 24
	}

	wordsRead, activeTime, effectiveWPM := CalculateSessionStats(stats, currentIndex, true)

	minutes := int(activeTime.Minutes())
	seconds := int(activeTime.Seconds()) % 60
	timeStr := fmt.Sprintf("%dm %ds", minutes, seconds)

	wpmStr := fmt.Sprintf("%.0f", effectiveWPM)
	if effectiveWPM < 1 {
		wpmStr = "-"
	}

	fmt.Print("\033[2J")

	row := height/2 - 3

	statsLines := []string{
		"--- Session Statistics ---",
		fmt.Sprintf("Words Read:     %d", wordsRead),
		fmt.Sprintf("Reading Time:   %s", timeStr),
		fmt.Sprintf("Effective WPM:  %s", wpmStr),
		"",
		"TIME LIMIT REACHED",
		"space: continue  b: bookmark  q: quit",
	}

	for i, line := range statsLines {
		col := (width / 2) - (len(line) / 2)
		if col < 0 {
			col = 0
		}
		fmt.Printf("\033[%d;%dH", row+i, col)

		if i == 0 || i == 5 {
			fmt.Print("\033[1;33m" + line + "\033[0m")
		} else if i >= 1 && i <= 3 {
			fmt.Print("\033[36m" + line + "\033[0m")
		} else {
			fmt.Print(line)
		}
	}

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

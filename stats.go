package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// SessionStats tracks in-memory statistics for current reading session
type SessionStats struct {
	sessionStartTime  time.Time
	sessionStartIndex int
	totalPauseTime    time.Duration
	pauseStartTime    time.Time
	pauseCount        int
}

// DailyStats stores persistent daily reading statistics
type DailyStats struct {
	Date       string `json:"date"`       // YYYY-MM-DD
	TotalWords int    `json:"totalWords"` // Words read today
	TotalTime  int64  `json:"totalTime"`  // Active reading time in seconds
}

// StatsStore maps dates to their statistics
type StatsStore map[string]DailyStats

// getStatsPath returns the path to stats.json in XDG config directory
func getStatsPath() (string, error) {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get user home directory: %w", err)
		}
		configDir = filepath.Join(home, ".config")
	}

	srConfigDir := filepath.Join(configDir, "sr")
	if err := os.MkdirAll(srConfigDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	return filepath.Join(srConfigDir, "stats.json"), nil
}

// LoadStats reads statistics from disk
func LoadStats() (StatsStore, error) {
	statsPath, err := getStatsPath()
	if err != nil {
		return make(StatsStore), err
	}

	data, err := os.ReadFile(statsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return make(StatsStore), nil
		}
		return make(StatsStore), fmt.Errorf("failed to read stats file: %w", err)
	}

	var store StatsStore
	if err := json.Unmarshal(data, &store); err != nil {
		return make(StatsStore), fmt.Errorf("failed to parse stats JSON: %w", err)
	}

	return store, nil
}

// SaveStats writes statistics to disk
func SaveStats(store StatsStore) error {
	statsPath, err := getStatsPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal stats: %w", err)
	}

	if err := os.WriteFile(statsPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write stats file: %w", err)
	}

	return nil
}

// CalculateSessionStats computes current session metrics
func CalculateSessionStats(stats *SessionStats, currentIndex int, isPaused bool) (wordsRead int, activeTime time.Duration, effectiveWPM float64) {
	wordsRead = currentIndex - stats.sessionStartIndex + 1

	totalTime := time.Since(stats.sessionStartTime)
	pauseTime := stats.totalPauseTime

	if isPaused && !stats.pauseStartTime.IsZero() {
		pauseTime += time.Since(stats.pauseStartTime)
	}

	activeTime = totalTime - pauseTime

	activeSeconds := activeTime.Seconds()
	if activeSeconds > 0.5 {
		effectiveWPM = float64(wordsRead) * 60.0 / activeSeconds
	}

	return
}

// UpdateDailyStats adds session statistics to today's daily total
func UpdateDailyStats(store StatsStore, wordsRead int, activeTime time.Duration) error {
	today := time.Now().Format("2006-01-02")

	stats, exists := store[today]
	if !exists {
		stats = DailyStats{
			Date:       today,
			TotalWords: 0,
			TotalTime:  0,
		}
	}

	stats.TotalWords += wordsRead
	stats.TotalTime += int64(activeTime.Seconds())

	store[today] = stats

	return nil
}

// InitializeSession creates a new session statistics tracker
func InitializeSession(startIndex int) *SessionStats {
	return &SessionStats{
		sessionStartTime:  time.Now(),
		sessionStartIndex: startIndex,
		totalPauseTime:    0,
		pauseCount:        0,
	}
}

// StartPause marks the beginning of a pause
func (s *SessionStats) StartPause() {
	s.pauseStartTime = time.Now()
	s.pauseCount++
}

// EndPause marks the end of a pause and accumulates pause time
func (s *SessionStats) EndPause() {
	if !s.pauseStartTime.IsZero() {
		s.totalPauseTime += time.Since(s.pauseStartTime)
		s.pauseStartTime = time.Time{} // Reset
	}
}

// SaveSessionStats persists session statistics to daily totals
func SaveSessionStats(store StatsStore, stats *SessionStats, currentIndex int) error {
	wordsRead, activeTime, _ := CalculateSessionStats(stats, currentIndex, false)

	if err := UpdateDailyStats(store, wordsRead, activeTime); err != nil {
		return err
	}

	return SaveStats(store)
}

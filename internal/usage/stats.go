package usage

import (
	"strings"
	"time"

	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/sessions"
)

const windowDays = 14

type DailyPoint struct {
	Date             string
	Tokens           int64
	InputTokens      int64
	OutputTokens     int64
	CacheReadTokens  int64
	CacheWriteTokens int64
	ReasoningTokens  int64
}

type LocalStats struct {
	TotalThreads     int
	ActiveThreads    int
	TotalTokens      int64
	InputTokens      int64
	OutputTokens     int64
	CacheReadTokens  int64
	CacheWriteTokens int64
	ReasoningTokens  int64
	PeakDayTokens    int64
	Daily            []DailyPoint
}

func ComputeLocalStats(store *sessions.Store, homePath string, now time.Time) LocalStats {
	if store == nil {
		store = sessions.NewStore()
	}
	utcNow := now.UTC()
	todayStart := time.Date(utcNow.Year(), utcNow.Month(), utcNow.Day(), 0, 0, 0, 0, time.UTC)
	windowStart := todayStart.AddDate(0, 0, -(windowDays - 1))
	windowStartMs := windowStart.UnixMilli()

	daily := make([]DailyPoint, windowDays)
	bucketByDate := make(map[string]int, windowDays)
	for dayOffset := 0; dayOffset < windowDays; dayOffset++ {
		dayDate := windowStart.AddDate(0, 0, dayOffset).Format("2006-01-02")
		daily[dayOffset] = DailyPoint{Date: dayDate}
		bucketByDate[dayDate] = dayOffset
	}

	stats := LocalStats{
		Daily: daily,
	}
	if strings.TrimSpace(homePath) == "" {
		return stats
	}

	allParsed, _ := store.ScanAll(homePath)
	for _, parsed := range allParsed {
		if parsed == nil {
			continue
		}
		isSubagent := strings.EqualFold(parsed.Summary.Origin, "subagent") || parsed.Summary.DelegationDepth > 0
		if !isSubagent {
			stats.TotalThreads++
			lastSeen := parsed.Summary.UpdatedAt
			if lastSeen <= 0 {
				lastSeen = parsed.Summary.CreatedAt
			}
			if lastSeen >= windowStartMs {
				stats.ActiveThreads++
			}
		}

		for _, event := range parsed.UsageEvents {
			eventTimeMs := event.Timestamp
			if eventTimeMs <= 0 {
				eventTimeMs = parsed.Summary.UpdatedAt
			}
			if eventTimeMs <= 0 {
				eventTimeMs = parsed.Summary.CreatedAt
			}
			if eventTimeMs <= 0 {
				continue
			}
			dayKey := time.UnixMilli(eventTimeMs).UTC().Format("2006-01-02")
			bucketIdx, inWindow := bucketByDate[dayKey]
			if !inWindow {
				continue
			}
			eventTotal := event.TotalTokens
			if eventTotal <= 0 {
				eventTotal = event.InputTokens + event.OutputTokens + event.CacheReadTokens + event.CacheWriteTokens
			}
			bucket := &stats.Daily[bucketIdx]
			bucket.Tokens += eventTotal
			bucket.InputTokens += event.InputTokens
			bucket.OutputTokens += event.OutputTokens
			bucket.CacheReadTokens += event.CacheReadTokens
			bucket.CacheWriteTokens += event.CacheWriteTokens
			bucket.ReasoningTokens += event.ReasoningTokens

			stats.TotalTokens += eventTotal
			stats.InputTokens += event.InputTokens
			stats.OutputTokens += event.OutputTokens
			stats.CacheReadTokens += event.CacheReadTokens
			stats.CacheWriteTokens += event.CacheWriteTokens
			stats.ReasoningTokens += event.ReasoningTokens
		}
	}

	for idx := range stats.Daily {
		if stats.Daily[idx].Tokens > stats.PeakDayTokens {
			stats.PeakDayTokens = stats.Daily[idx].Tokens
		}
	}
	return stats
}

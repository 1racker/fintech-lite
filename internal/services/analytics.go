package services

import (
    "math"
    "time"

    "github.com/1racker/fintech-lite/internal/models"
)

type Analytics struct {
    Total          float64                `json:"total"`
    Average        float64                `json:"average"`
    Min            float64                `json:"min"`
    Max            float64                `json:"max"`
    Frequency      map[string]int         `json:"frequency"`
    Mode           string                 `json:"mode"`
    Count          int                    `json:"count"`
    DailyAverage   float64                `json:"daily_average"`
    WeeklySpending float64                `json:"weekly_spending"`
    MonthlySpending float64               `json:"monthly_spending"`
    ByCategory     map[string]CategoryStats `json:"by_category"`
}

type CategoryStats struct {
    Total   float64 `json:"total"`
    Count   int     `json:"count"`
    Average float64 `json:"average"`
}

func CalculateAnalytics(transactions []models.Transaction) Analytics {
    var analytics Analytics
    n := len(transactions)
    
    if n == 0 {
        return analytics
    }

    total := 0.0
    minVal := math.MaxFloat64
    maxVal := -math.MaxFloat64
    freq := make(map[string]int)
    categoryStats := make(map[string]CategoryStats)

    now := time.Now()
    weekAgo := now.AddDate(0, 0, -7)
    monthAgo := now.AddDate(0, -1, 0)

    var dailyTotal, weeklyTotal, monthlyTotal float64
    dailyCount, weeklyCount, monthlyCount := 0, 0, 0

    for _, t := range transactions {
        // Основная статистика
        total += t.Amount
        if t.Amount < minVal {
            minVal = t.Amount
        }
        if t.Amount > maxVal {
            maxVal = t.Amount
        }
        freq[t.Category]++

        stats := categoryStats[t.Category]
        stats.Total += t.Amount
        stats.Count++
        stats.Average = stats.Total / float64(stats.Count)
        categoryStats[t.Category] = stats

        if t.CreatedAt.After(now.AddDate(0, 0, -1)) {
            dailyTotal += t.Amount
            dailyCount++
        }
        if t.CreatedAt.After(weekAgo) {
            weeklyTotal += t.Amount
            weeklyCount++
        }
        if t.CreatedAt.After(monthAgo) {
            monthlyTotal += t.Amount
            monthlyCount++
        }
    }

    mode := ""
    maxFreq := 0
    for cat, count := range freq {
        if count > maxFreq {
            maxFreq = count
            mode = cat
        }
    }

    analytics = Analytics{
        Total:          total,
        Average:        total / float64(n),
        Min:            minVal,
        Max:            maxVal,
        Frequency:      freq,
        Mode:           mode,
        Count:          n,
        DailyAverage:   dailyTotal,
        WeeklySpending: weeklyTotal,
        MonthlySpending: monthlyTotal,
        ByCategory:     categoryStats,
    }

    return analytics
}
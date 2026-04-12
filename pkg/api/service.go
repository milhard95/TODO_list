package api

import (
	"TODO_list/pkg/db"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	dateFormat       = "20060102"
	searchDateFormat = "02.01.2006"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	jsonData, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "error JSON serialization", http.StatusInternalServerError)
		return
	}

	w.Write(jsonData)
}

func checkDate(task *db.Task) error {
	now := time.Now()
	today := now.Format(dateFormat)

	if strings.TrimSpace(task.Date) == "" {
		task.Date = today
		return nil
	}

	taskDate, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("incorrect date format: %w", err)
	}

	if task.Date == today {
		return nil
	}

	if strings.TrimSpace(task.Repeat) != "" {
		if !afterNow(taskDate, now) {
			nextDate, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return fmt.Errorf("error calculating the next date: %w", err)
			}
			task.Date = nextDate
		}
	} else {
		if !afterNow(taskDate, now) {
			task.Date = today
		}
	}

	return nil
}

func afterNow(date, now time.Time) bool {
	date = dateWithoutTime(date)
	now = dateWithoutTime(now)
	return date.After(now)
}

func dateWithoutTime(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.Local)
}

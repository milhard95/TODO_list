package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func nextDayHandler(w http.ResponseWriter, r *http.Request) {

	pNow := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	var err error

	if pNow == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(dateFormat, pNow)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid format of the now parameter"})
			return
		}
	}

	nextDate, err := NextDate(now, date, repeat)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(nextDate))
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	startDate, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("incorrect date format: %w", err)
	}

	if strings.TrimSpace(repeat) == "" {
		return "", fmt.Errorf("it is necessary to fill in the repetition rule.")
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("incorrect format of the repetition rule")
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", fmt.Errorf("unsupported rule format d")
		}

		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("incorrect day interval: %w", err)
		}

		if interval < 1 || interval > 400 {
			return "", fmt.Errorf("the interval between days should be between 1 and 400")
		}

		nextDate := startDate.AddDate(0, 0, interval)
		for !afterNow(nextDate, now) {
			nextDate = nextDate.AddDate(0, 0, interval)
		}

		return nextDate.Format(dateFormat), nil

	case "y":
		if len(parts) != 1 {
			return "", fmt.Errorf("unsupported rule format y")
		}

		nextDate := startDate.AddDate(1, 0, 0)
		for !afterNow(nextDate, now) {
			nextDate = nextDate.AddDate(1, 0, 0)
		}

		return nextDate.Format(dateFormat), nil

	default:
		return "", fmt.Errorf("unsupported repetition rule format: %s", parts[0])
	}
}

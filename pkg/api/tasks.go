package api

import (
	"TODO_list/pkg/db"
	"net/http"
	"strings"
	"time"
)

const searchDateFormat = "02.01.2006"

func tasksHandler(w http.ResponseWriter, r *http.Request) {

	textSearch := strings.TrimSpace(r.URL.Query().Get("search"))

	list, err := getTasks(textSearch, 50)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string][]*db.Task{"tasks": list})
}

func getTasks(textSearch string, limit int) ([]*db.Task, error) {

	if textSearch == "" {
		return db.Tasks(limit)
	}

	t, err := time.Parse(searchDateFormat, textSearch)
	if err == nil {
		date := t.Format(dateFormat)
		return db.GetTasksByDate(date, limit)
	}

	return db.GetTasks(textSearch, limit)

}

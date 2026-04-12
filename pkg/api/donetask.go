package api

import (
	"TODO_list/pkg/db"
	"database/sql"
	"errors"
	"strings"
	"time"
)

func DoneTask(id string) error {

	t, err := db.GetTask(id)
	if err == sql.ErrNoRows {
		return errors.New("task not found")
	}
	if err != nil {
		return err
	}
	if strings.TrimSpace(t.Repeat) == "" {
		n, err := db.DeleteTask(id)
		if err != nil {
			return err
		}
		if n == 0 {
			return errors.New("task not found")
		}
		return nil
	}
	prevDate, err := time.Parse(dateFormat, t.Date)
	if err != nil {
		return errors.New("incorrect date format")
	}
	nextDate, err := NextDate(prevDate, t.Date, t.Repeat)
	if err != nil {
		return err
	}
	return db.UpdateDate(nextDate, id)

}

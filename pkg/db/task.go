package db

import (
	"database/sql"
	"fmt"
	"strconv"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

const (
	dateFormat = "20060102"
)

func AddTask(task *Task) (string, error) {

	res, err := db.Exec(`INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`,
		task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return "", err
	}

	intId, err := res.LastInsertId()
	if err == nil {
		return strconv.FormatInt(intId, 10), err
	}

	return "", err
}

func Tasks(limit int) ([]*Task, error) {

	rows, err := db.Query("SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*Task, 0)

	for rows.Next() {
		task := &Task{}
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		list = append(list, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

func GetTasksByDate(date string, limit int) ([]*Task, error) {

	rows, err := db.Query(`SELECT id, date, title, comment, repeat
			FROM scheduler WHERE date = ? ORDER BY date, id LIMIT ?`, date, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Task

	for rows.Next() {
		task := &Task{}
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		list = append(list, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

func GetTasks(textSearch string, limit int) ([]*Task, error) {

	textSearch = "%" + textSearch + "%"

	rows, err := db.Query(`SELECT id, date, title, comment, repeat FROM scheduler
		WHERE lower(title) LIKE lower(:textSearch) OR lower(comment) LIKE lower(:textSearch) ORDER BY date, id LIMIT :limit`,
		sql.Named("textSearch", textSearch), sql.Named("limit", limit))

	if err != nil {
		return []*Task{}, err
	}
	defer rows.Close()

	list := make([]*Task, 0)

	for rows.Next() {
		task := &Task{}
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return []*Task{}, err
		}
		list = append(list, task)
	}

	if err = rows.Err(); err != nil {
		return []*Task{}, err
	}

	return list, nil
}

func GetTask(id string) (*Task, error) {
	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`

	task := &Task{}
	err := db.QueryRow(query, id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return nil, fmt.Errorf("task with ID %s not found: %w", id, err)
	}

	return task, nil
}

func UpdateTask(task *Task) error {
	res, err := db.Exec(`UPDATE scheduler SET date=?, title=?, comment=?, repeat=? WHERE id=?`,
		task.Date, task.Title, task.Comment, task.Repeat, task.ID)

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for updating task`)
	}
	return err
}

func DeleteTask(id string) (int64, error) {
	res, err := db.Exec(`DELETE FROM scheduler WHERE id=?`, id)
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

func UpdateDate(date, id string) error {
	_, err := db.Exec(`UPDATE scheduler SET date=? WHERE id=?`, date, id)
	return err
}

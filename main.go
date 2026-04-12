package main

import (
	"TODO_list/pkg/db"
	"TODO_list/pkg/server"
	"fmt"
)

func main() {

	err := db.InitDB("scheduler.db")
	if err != nil {
		panic(fmt.Errorf("database initialization error: %w", err))
	}

	server.StartServer("web")
}

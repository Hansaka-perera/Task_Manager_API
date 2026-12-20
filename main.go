package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type Task struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      bool   `json:"completed"`
}

var tasks = []Task{

	{ID: "1", Title: "Task 1", Description: "This is the first task", Status: false},
	{ID: "2", Title: "Task 2", Description: "This is the Second task", Status: false},
	{ID: "3", Title: "Task 3", Description: "This is the third task", Status: false},
}
var nextID = 4

func homeHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:

		if r.URL.Path != "/tasks" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(tasks)
			return

		}

		if !strings.HasPrefix(r.URL.Path, "/notes/") {
			http.NotFound(w, r)
			return
		}

	}
}

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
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

		if r.URL.Path == "/tasks" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(tasks)
			return

		}

		if !strings.HasPrefix(r.URL.Path, "/tasks/") {
			http.NotFound(w, r)
			return
		}

		idText := strings.TrimPrefix(r.URL.Path, "/tasks/")

		id, err := strconv.Atoi(idText)
		if err != nil || id < 1 {
			http.Error(w, "Invalid task ID", http.StatusBadRequest)
			return
		}

		for _, task := range tasks {
			if task.ID == idText {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(task)
				return
			}
		}

		http.Error(w, "Task not found", http.StatusNotFound)

	case http.MethodPost:

		if r.URL.Path != "/tasks" {
			http.NotFound(w, r)
			return
		}

		var task Task

		err := json.NewDecoder(r.Body).Decode(&task)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		task.ID = strconv.Itoa(nextID)
		nextID++

		tasks = append(tasks, task)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)

	case http.MethodPut:

		if !strings.HasPrefix(r.URL.Path, "/tasks/") {
			http.NotFound(w, r)
			return
		}

		idText := strings.TrimPrefix(r.URL.Path, "/tasks/")

		id, err := strconv.Atoi(idText)
		if err != nil || id < 1 {
			http.Error(w, "Invalid task ID", http.StatusBadRequest)
			return
		}

		var updatedTask Task

		err = json.NewDecoder(r.Body).Decode(&updatedTask)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		for i, task := range tasks {
			if task.ID == idText {

				tasks[i].Title = updatedTask.Title
				tasks[i].Description = updatedTask.Description
				tasks[i].Status = updatedTask.Status

				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(tasks[i])
				return
			}
		}

		http.Error(w, "Task not found", http.StatusNotFound)

	case http.MethodDelete:

		if !strings.HasPrefix(r.URL.Path, "/tasks/") {
			http.NotFound(w, r)
			return
		}

		idText := strings.TrimPrefix(r.URL.Path, "/tasks/")

		id, err := strconv.Atoi(idText)
		if err != nil || id < 1 {
			http.Error(w, "Invalid task ID", http.StatusBadRequest)
			return
		}

		for i, task := range tasks {
			if task.ID == idText {

				tasks = append(tasks[:i], tasks[i+1:]...)

				fmt.Fprintln(w, "Task deleted successfully")
				return
			}
		}

		http.Error(w, "Task not found", http.StatusNotFound)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)

	}

}

func main() {

	http.HandleFunc("/", homeHandler)

	fmt.Println("Tasks API running at http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

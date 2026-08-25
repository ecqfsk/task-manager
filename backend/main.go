package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	tasks   []Task
	mutex   sync.RWMutex
	nextID  int = 1
)

func init() {
	tasks = make([]Task, 0)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/tasks", handleTasks)
	mux.HandleFunc("/tasks/", handleTaskDetail)

	log.Println("Servidor rodando em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", enableCORS(mux)))
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func handleTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		getAllTasks(w)
	case http.MethodPost:
		creatTask(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func handleTaskDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	idStr = strings.TrimSuffix(idStr, "/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"erro": "ID inválido"})
		return
	}

	switch r.Method {
	case http.MethodPut:
		if strings.HasSuffix(r.URL.Path, "/toggle") {
			toggleTask(w, id)
		} else {
			updateTask(w, r, id)
		}
	case http.MethodDelete:
		deleteTask(w, id)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func getAllTasks(w http.ResponseWriter) {
	mutex.RLock()
	defer mutex.RUnlock()

	if len(tasks) == 0 {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]Task{})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(tasks)
}

func creatTask(w http.ResponseWriter, r *http.Request) {
	var newTask Task

	err := json.NewDecoder(r.Body).Decode(&newTask)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"erro": "Dados inválidos"})
		return
	}

	if newTask.Title == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"erro": "Título é obrigatório"})
		return
	}

	mutex.Lock()
	newTask.ID = nextID
	newTask.CreatedAt = time.Now()
	nextID++
	tasks = append(tasks, newTask)
	mutex.Unlock()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newTask)
}

func updateTask(w http.ResponseWriter, r *http.Request, id int) {
	var updatedTask Task

	err := json.NewDecoder(r.Body).Decode(&updatedTask)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"erro": "Dados inválidos"})
		return
	}

	mutex.Lock()
	defer mutex.Unlock()

	for i, task := range tasks {
		if task.ID == id {
			tasks[i].Title = updatedTask.Title
			tasks[i].Completed = updatedTask.Completed
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(tasks[i])
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"erro": "Tarefa não encontrada"})
}

func toggleTask(w http.ResponseWriter, id int) {
	mutex.Lock()
	defer mutex.Unlock()

	for i, task := range tasks {
		if task.ID == id {
			tasks[i].Completed = !tasks[i].Completed
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(tasks[i])
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"erro": "Tarefa não encontrada"})
}

func deleteTask(w http.ResponseWriter, id int) {
	mutex.Lock()
	defer mutex.Unlock()

	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"erro": "Tarefa não encontrada"})
}
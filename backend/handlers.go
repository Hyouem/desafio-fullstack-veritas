package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

var taskStore = NewTaskStore()

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		getTasks(w)

	case http.MethodPost:
		createTask(w, r)

	default:
		http.Error(
			w,
			"Metodo nao permitido",
			http.StatusMethodNotAllowed,
		)
	}
}

func taskByIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idText := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idText)

	if err != nil || id <= 0 {
		http.Error(
			w,
			"ID invalido",
			http.StatusBadRequest,
		)
		return
	}

	switch r.Method {
	case http.MethodPut:
		updateTask(w, r, id)

	case http.MethodDelete:
		deleteTask(w, id)

	default:
		http.Error(
			w,
			"Metodo nao permitido",
			http.StatusMethodNotAllowed,
		)
	}
}

func getTasks(w http.ResponseWriter) {
	json.NewEncoder(w).Encode(taskStore.List())
}

func createTask(w http.ResponseWriter, r *http.Request) {
	var task Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(
			w,
			"JSON invalido",
			http.StatusBadRequest,
		)
		return
	}

	if errMessage := validateTask(&task); errMessage != "" {
		http.Error(
			w,
			errMessage,
			http.StatusBadRequest,
		)
		return
	}

	task = taskStore.Create(task)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

func updateTask(
	w http.ResponseWriter,
	r *http.Request,
	id int,
) {
	var updatedTask Task

	if err := json.NewDecoder(r.Body).Decode(&updatedTask); err != nil {
		http.Error(
			w,
			"JSON invalido",
			http.StatusBadRequest,
		)
		return
	}

	if errMessage := validateTask(&updatedTask); errMessage != "" {
		http.Error(
			w,
			errMessage,
			http.StatusBadRequest,
		)
		return
	}

	task, found := taskStore.Update(id, updatedTask)

	if !found {
		http.Error(
			w,
			"Tarefa nao encontrada",
			http.StatusNotFound,
		)
		return
	}

	json.NewEncoder(w).Encode(task)
}

func deleteTask(w http.ResponseWriter, id int) {
	if !taskStore.Delete(id) {
		http.Error(
			w,
			"Tarefa nao encontrada",
			http.StatusNotFound,
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func validateTask(task *Task) string {
	task.Title = strings.TrimSpace(task.Title)
	task.Description = strings.TrimSpace(task.Description)

	if task.Title == "" {
		return "Titulo obrigatorio"
	}

	if !isValidStatus(task.Status) {
		return "Status invalido"
	}

	return ""
}

func isValidStatus(status string) bool {
	return status == "todo" ||
		status == "in_progress" ||
		status == "done"
}

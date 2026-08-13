package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func resetTaskStore() {
	taskStore = NewTaskStore()
}

func TestCreateTask(t *testing.T) {
	resetTaskStore()

	body := `{
"title": "Criar API",
"description": "Implementar endpoint",
"status": "todo"
}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		strings.NewReader(body),
	)

	response := httptest.NewRecorder()

	tasksHandler(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf(
			"esperava status %d, recebeu %d",
			http.StatusCreated,
			response.Code,
		)
	}

	var task Task

	if err := json.NewDecoder(response.Body).Decode(&task); err != nil {
		t.Fatalf("resposta JSON invalida: %v", err)
	}

	if task.ID != 1 {
		t.Errorf("esperava ID 1, recebeu %d", task.ID)
	}

	if task.Title != "Criar API" {
		t.Errorf("titulo inesperado: %q", task.Title)
	}

	if task.Status != "todo" {
		t.Errorf("status inesperado: %q", task.Status)
	}
}

func TestCreateTaskTrimsFields(t *testing.T) {
	resetTaskStore()

	body := `{
"title": "  Tarefa com espaços  ",
"description": "  Descrição com espaços  ",
"status": "todo"
}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		strings.NewReader(body),
	)

	response := httptest.NewRecorder()

	tasksHandler(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf(
			"esperava status %d, recebeu %d",
			http.StatusCreated,
			response.Code,
		)
	}

	var task Task

	if err := json.NewDecoder(response.Body).Decode(&task); err != nil {
		t.Fatalf("resposta JSON invalida: %v", err)
	}

	if task.Title != "Tarefa com espaços" {
		t.Errorf("titulo nao foi normalizado: %q", task.Title)
	}

	if task.Description != "Descrição com espaços" {
		t.Errorf(
			"descricao nao foi normalizada: %q",
			task.Description,
		)
	}
}

func TestCreateTaskWithoutTitle(t *testing.T) {
	resetTaskStore()

	body := `{
"title": "   ",
"description": "Sem titulo",
"status": "todo"
}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		strings.NewReader(body),
	)

	response := httptest.NewRecorder()

	tasksHandler(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"esperava status %d, recebeu %d",
			http.StatusBadRequest,
			response.Code,
		)
	}
}

func TestCreateTaskWithInvalidStatus(t *testing.T) {
	resetTaskStore()

	body := `{
"title": "Tarefa",
"description": "Status invalido",
"status": "invalid"
}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		strings.NewReader(body),
	)

	response := httptest.NewRecorder()

	tasksHandler(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"esperava status %d, recebeu %d",
			http.StatusBadRequest,
			response.Code,
		)
	}
}

func TestGetTasks(t *testing.T) {
	resetTaskStore()

	taskStore.Create(Task{
		Title:       "Primeira",
		Description: "Primeira tarefa",
		Status:      "todo",
	})

	taskStore.Create(Task{
		Title:       "Segunda",
		Description: "Segunda tarefa",
		Status:      "in_progress",
	})

	request := httptest.NewRequest(
		http.MethodGet,
		"/tasks",
		nil,
	)

	response := httptest.NewRecorder()

	tasksHandler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"esperava status %d, recebeu %d",
			http.StatusOK,
			response.Code,
		)
	}

	var tasks []Task

	if err := json.NewDecoder(response.Body).Decode(&tasks); err != nil {
		t.Fatalf("resposta JSON invalida: %v", err)
	}

	if len(tasks) != 2 {
		t.Fatalf(
			"esperava 2 tarefas, recebeu %d",
			len(tasks),
		)
	}
}

func TestUpdateTask(t *testing.T) {
	resetTaskStore()

	created := taskStore.Create(Task{
		Title:       "Original",
		Description: "Descricao original",
		Status:      "todo",
	})

	body := `{
"title": "Atualizada",
"description": "Descricao atualizada",
"status": "in_progress"
}`

	request := httptest.NewRequest(
		http.MethodPut,
		"/tasks/1",
		strings.NewReader(body),
	)

	response := httptest.NewRecorder()

	taskByIDHandler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"esperava status %d, recebeu %d",
			http.StatusOK,
			response.Code,
		)
	}

	var task Task

	if err := json.NewDecoder(response.Body).Decode(&task); err != nil {
		t.Fatalf("resposta JSON invalida: %v", err)
	}

	if task.ID != created.ID {
		t.Errorf(
			"esperava ID %d, recebeu %d",
			created.ID,
			task.ID,
		)
	}

	if task.Status != "in_progress" {
		t.Errorf("status inesperado: %q", task.Status)
	}
}

func TestUpdateTaskNotFound(t *testing.T) {
	resetTaskStore()

	body := `{
"title": "Inexistente",
"description": "",
"status": "todo"
}`

	request := httptest.NewRequest(
		http.MethodPut,
		"/tasks/999",
		strings.NewReader(body),
	)

	response := httptest.NewRecorder()

	taskByIDHandler(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf(
			"esperava status %d, recebeu %d",
			http.StatusNotFound,
			response.Code,
		)
	}
}

func TestDeleteTask(t *testing.T) {
	resetTaskStore()

	task := taskStore.Create(Task{
		Title:  "Excluir",
		Status: "done",
	})

	request := httptest.NewRequest(
		http.MethodDelete,
		"/tasks/1",
		nil,
	)

	response := httptest.NewRecorder()

	taskByIDHandler(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf(
			"esperava status %d, recebeu %d",
			http.StatusNoContent,
			response.Code,
		)
	}

	if taskStore.Delete(task.ID) {
		t.Fatal("tarefa ainda existe apos DELETE")
	}
}

func TestDeleteTaskNotFound(t *testing.T) {
	resetTaskStore()

	request := httptest.NewRequest(
		http.MethodDelete,
		"/tasks/999",
		nil,
	)

	response := httptest.NewRecorder()

	taskByIDHandler(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf(
			"esperava status %d, recebeu %d",
			http.StatusNotFound,
			response.Code,
		)
	}
}

func TestInvalidTaskID(t *testing.T) {
	resetTaskStore()

	request := httptest.NewRequest(
		http.MethodDelete,
		"/tasks/abc",
		nil,
	)

	response := httptest.NewRecorder()

	taskByIDHandler(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"esperava status %d, recebeu %d",
			http.StatusBadRequest,
			response.Code,
		)
	}
}

func TestUnsupportedMethod(t *testing.T) {
	resetTaskStore()

	request := httptest.NewRequest(
		http.MethodPatch,
		"/tasks",
		nil,
	)

	response := httptest.NewRecorder()

	tasksHandler(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"esperava status %d, recebeu %d",
			http.StatusMethodNotAllowed,
			response.Code,
		)
	}
}

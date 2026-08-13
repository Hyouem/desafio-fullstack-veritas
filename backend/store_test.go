package main

import "testing"

func TestTaskStoreCreateAndList(t *testing.T) {
	store := NewTaskStore()

	created := store.Create(Task{
		Title:       "Criar testes",
		Description: "Testar o armazenamento",
		Status:      "todo",
	})

	if created.ID != 1 {
		t.Fatalf(
			"esperava ID 1, recebeu %d",
			created.ID,
		)
	}

	tasks := store.List()

	if len(tasks) != 1 {
		t.Fatalf(
			"esperava 1 tarefa, recebeu %d",
			len(tasks),
		)
	}

	if tasks[0] != created {
		t.Errorf(
			"tarefa armazenada diferente da criada: %+v",
			tasks[0],
		)
	}
}

func TestTaskStoreGeneratesSequentialIDs(t *testing.T) {
	store := NewTaskStore()

	first := store.Create(Task{
		Title:  "Primeira",
		Status: "todo",
	})

	second := store.Create(Task{
		Title:  "Segunda",
		Status: "todo",
	})

	if first.ID != 1 {
		t.Errorf(
			"esperava primeiro ID 1, recebeu %d",
			first.ID,
		)
	}

	if second.ID != 2 {
		t.Errorf(
			"esperava segundo ID 2, recebeu %d",
			second.ID,
		)
	}
}

func TestTaskStoreUpdate(t *testing.T) {
	store := NewTaskStore()

	created := store.Create(Task{
		Title:       "Tarefa original",
		Description: "Descricao original",
		Status:      "todo",
	})

	updated, found := store.Update(
		created.ID,
		Task{
			Title:       "Tarefa atualizada",
			Description: "Descricao atualizada",
			Status:      "in_progress",
		},
	)

	if !found {
		t.Fatal("esperava encontrar a tarefa")
	}

	if updated.ID != created.ID {
		t.Errorf(
			"esperava manter ID %d, recebeu %d",
			created.ID,
			updated.ID,
		)
	}

	if updated.Title != "Tarefa atualizada" {
		t.Errorf(
			"titulo inesperado: %q",
			updated.Title,
		)
	}

	if updated.Status != "in_progress" {
		t.Errorf(
			"status inesperado: %q",
			updated.Status,
		)
	}
}

func TestTaskStoreUpdateNotFound(t *testing.T) {
	store := NewTaskStore()

	_, found := store.Update(
		999,
		Task{
			Title:  "Inexistente",
			Status: "todo",
		},
	)

	if found {
		t.Fatal("nao esperava encontrar a tarefa")
	}
}

func TestTaskStoreDelete(t *testing.T) {
	store := NewTaskStore()

	created := store.Create(Task{
		Title:  "Excluir tarefa",
		Status: "todo",
	})

	deleted := store.Delete(created.ID)

	if !deleted {
		t.Fatal("esperava excluir a tarefa")
	}

	tasks := store.List()

	if len(tasks) != 0 {
		t.Fatalf(
			"esperava store vazio, recebeu %d tarefa(s)",
			len(tasks),
		)
	}
}

func TestTaskStoreDeleteNotFound(t *testing.T) {
	store := NewTaskStore()

	if store.Delete(999) {
		t.Fatal("nao esperava excluir uma tarefa inexistente")
	}
}

func TestTaskStoreListReturnsCopy(t *testing.T) {
	store := NewTaskStore()

	store.Create(Task{
		Title:  "Original",
		Status: "todo",
	})

	tasks := store.List()
	tasks[0].Title = "Alterada externamente"

	storedTasks := store.List()

	if storedTasks[0].Title != "Original" {
		t.Errorf(
			"List permitiu alterar o estado interno: %q",
			storedTasks[0].Title,
		)
	}
}

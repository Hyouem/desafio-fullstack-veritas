package main

import "sync"

type TaskStore struct {
	mu     sync.RWMutex
	tasks  []Task
	nextID int
}

func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks:  []Task{},
		nextID: 1,
	}
}

func (s *TaskStore) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]Task, len(s.tasks))
	copy(tasks, s.tasks)

	return tasks
}

func (s *TaskStore) Create(task Task) Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	task.ID = s.nextID
	s.nextID++

	s.tasks = append(s.tasks, task)

	return task
}

func (s *TaskStore) Update(id int, updatedTask Task) (Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for index, task := range s.tasks {
		if task.ID == id {
			updatedTask.ID = id
			s.tasks[index] = updatedTask

			return updatedTask, true
		}
	}

	return Task{}, false
}

func (s *TaskStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for index, task := range s.tasks {
		if task.ID == id {
			s.tasks = append(
				s.tasks[:index],
				s.tasks[index+1:]...,
			)

			return true
		}
	}

	return false
}

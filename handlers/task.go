package handlers

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/labstack/echo/v4"
)

// Task is one to-do item.
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// TaskStore keeps tasks in memory.
type TaskStore struct {
	mu     sync.Mutex
	tasks  map[int]Task
	nextID int
}

func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks:  make(map[int]Task),
		nextID: 1,
	}
}

// CreateTask handles POST /tasks
func (s *TaskStore) CreateTask(c echo.Context) error {
	var in Task
	if err := c.Bind(&in); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid body"})
	}

	s.mu.Lock()
	in.ID = s.nextID
	s.nextID++
	s.tasks[in.ID] = in
	s.mu.Unlock()

	return c.JSON(http.StatusCreated, in)
}

// GetTasks handles GET /tasks
func (s *TaskStore) GetTasks(c echo.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	list := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		list = append(list, t)
	}
	return c.JSON(http.StatusOK, list)
}

// GetTask handles GET /tasks/:id
func (s *TaskStore) GetTask(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid id"})
	}

	s.mu.Lock()
	task, ok := s.tasks[id]
	s.mu.Unlock()

	if !ok {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "not found"})
	}
	return c.JSON(http.StatusOK, task)
}

// UpdateTask handles PUT /tasks/:id (edit title, mark done/undone)
func (s *TaskStore) UpdateTask(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid id"})
	}

	var in Task
	if err := c.Bind(&in); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid body"})
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "not found"})
	}
	in.ID = id
	s.tasks[id] = in
	return c.JSON(http.StatusOK, in)
}

// DeleteTask handles DELETE /tasks/:id
func (s *TaskStore) DeleteTask(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid id"})
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "not found"})
	}
	delete(s.tasks, id)
	return c.NoContent(http.StatusNoContent)
}

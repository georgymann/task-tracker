package app

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"task-tracker/internal/dto"
	"task-tracker/internal/storage"

	"github.com/labstack/echo/v4"
)

type taskHandler struct {
	store storage.Storage
}

type taskInput struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Priority    int32      `json:"priority"`
	Status      dto.Status `json:"status"`
}

func readTask(c echo.Context) (dto.Task, error) {
	var input taskInput
	body := http.MaxBytesReader(c.Response(), c.Request().Body, 1<<20)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return dto.Task{}, bodyError(err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return dto.Task{}, bodyError(err)
	}

	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		return dto.Task{}, echo.NewHTTPError(http.StatusBadRequest, "title is required")
	}
	switch input.Status {
	case "":
		input.Status = dto.StatusToDo
	case dto.StatusToDo, dto.StatusWip, dto.StatusDone:
	default:
		return dto.Task{}, echo.NewHTTPError(http.StatusBadRequest, "status must be todo, in_progress or done")
	}

	return dto.Task{
		Title:       input.Title,
		Description: input.Description,
		Priority:    int(input.Priority),
		Status:      input.Status,
		IsCompleted: input.Status == dto.StatusDone,
	}, nil
}

func bodyError(err error) error {
	var limitErr *http.MaxBytesError
	if errors.As(err, &limitErr) {
		return echo.NewHTTPError(http.StatusRequestEntityTooLarge)
	}
	return echo.NewHTTPError(http.StatusBadRequest, "expected a single JSON object with task fields")
}

func taskID(c echo.Context) (int, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 32)
	if err != nil || id < 1 {
		return 0, echo.NewHTTPError(http.StatusBadRequest, "id must be a positive integer")
	}
	return int(id), nil
}

func storageError(err error) error {
	if errors.Is(err, storage.ErrTaskNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, "task not found")
	}
	return err
}

func (h taskHandler) list(c echo.Context) error {
	tasks, err := h.store.ListTasks(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, tasks)
}

func (h taskHandler) create(c echo.Context) error {
	task, err := readTask(c)
	if err != nil {
		return err
	}
	task, err = h.store.CreateTask(c.Request().Context(), task)
	if err != nil {
		return err
	}
	c.Response().Header().Set(echo.HeaderLocation, "/tasks/"+strconv.Itoa(task.ID))
	return c.JSON(http.StatusCreated, task)
}

func (h taskHandler) get(c echo.Context) error {
	id, err := taskID(c)
	if err != nil {
		return err
	}
	task, err := h.store.GetTask(c.Request().Context(), id)
	if err != nil {
		return storageError(err)
	}
	return c.JSON(http.StatusOK, task)
}

func (h taskHandler) update(c echo.Context) error {
	id, err := taskID(c)
	if err != nil {
		return err
	}
	task, err := readTask(c)
	if err != nil {
		return err
	}
	task.ID = id
	if err := h.store.UpdateTask(c.Request().Context(), task); err != nil {
		return storageError(err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h taskHandler) delete(c echo.Context) error {
	id, err := taskID(c)
	if err != nil {
		return err
	}
	if err := h.store.DeleteTask(c.Request().Context(), id); err != nil {
		return storageError(err)
	}
	return c.NoContent(http.StatusNoContent)
}

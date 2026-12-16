package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"task-tracker/internal/dto"
	"task-tracker/internal/storage"
)

func TestTaskLifecycle(t *testing.T) {
	api := BuildApp(storage.NewMemoryStorage())
	request := func(method, path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		api.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d, body: %s", method, path, w.Code, status, w.Body)
		}
		return w
	}

	empty := request(http.MethodGet, "/tasks", "", http.StatusOK)
	if strings.TrimSpace(empty.Body.String()) != "[]" {
		t.Fatalf("empty list: %s", empty.Body)
	}
	created := request(http.MethodPost, "/tasks", `{"title":"  Review the API  ", "priority":2}`, http.StatusCreated)
	location := created.Header().Get("Location")
	if location != "/tasks/1" {
		t.Fatalf("unexpected Location: %q", location)
	}
	var task dto.Task
	if err := json.Unmarshal(created.Body.Bytes(), &task); err != nil {
		t.Fatal(err)
	}
	if task.Title != "Review the API" || task.Status != dto.StatusToDo || task.IsCompleted {
		t.Fatalf("unexpected created task: %+v", task)
	}
	list := request(http.MethodGet, "/tasks", "", http.StatusOK)
	var tasks []dto.Task
	if err := json.Unmarshal(list.Body.Bytes(), &tasks); err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].ID != task.ID {
		t.Fatalf("unexpected task list: %+v", tasks)
	}

	request(http.MethodPut, location, `{"title":"Review complete","status":"done"}`, http.StatusNoContent)
	updated := request(http.MethodGet, location, "", http.StatusOK)
	var saved dto.Task
	if err := json.Unmarshal(updated.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Title != "Review complete" || !saved.IsCompleted || !saved.CreatedAt.Equal(task.CreatedAt) {
		t.Fatalf("unexpected updated task: %+v", saved)
	}

	request(http.MethodDelete, location, "", http.StatusNoContent)
	request(http.MethodGet, location, "", http.StatusNotFound)
	request(http.MethodPut, location, `{"title":"Missing"}`, http.StatusNotFound)
	request(http.MethodDelete, location, "", http.StatusNotFound)
	request(http.MethodGet, "/tasks/0", "", http.StatusBadRequest)
	request(http.MethodPost, "/tasks", `{"title":"   "}`, http.StatusBadRequest)
	request(http.MethodPost, "/tasks", `{"title":"A","status":"unknown"}`, http.StatusBadRequest)
	request(http.MethodPost, "/tasks", `{"title":"A"}{}`, http.StatusBadRequest)
	request(http.MethodPost, "/tasks", `{"title":"`+strings.Repeat("x", 1<<20)+`"}`, http.StatusRequestEntityTooLarge)
}

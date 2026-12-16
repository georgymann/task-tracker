package app

import (
	"net/http"

	"task-tracker/internal/storage"

	"github.com/labstack/echo/v4"
)

func BuildApp(store storage.Storage) *echo.Echo {
	e := echo.New()

	tasks := taskHandler{store: store}
	e.GET("/tasks", tasks.list)
	e.POST("/tasks", tasks.create)
	e.GET("/tasks/:id", tasks.get)
	e.PUT("/tasks/:id", tasks.update)
	e.DELETE("/tasks/:id", tasks.delete)

	// Keep internal errors in server logs and return a generic message to clients.
	defaultHandler := e.HTTPErrorHandler
	e.HTTPErrorHandler = func(err error, c echo.Context) {
		if _, ok := err.(*echo.HTTPError); !ok {
			c.Logger().Error(err)
			err = echo.NewHTTPError(http.StatusInternalServerError)
		}
		defaultHandler(err, c)
	}
	return e
}

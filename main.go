package main

import (
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"go-echo-todo/handlers"
)

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	store := handlers.NewTaskStore()

	e.GET("/tasks", store.GetTasks)
	e.POST("/tasks", store.CreateTask)
	e.GET("/tasks/:id", store.GetTask)
	e.PUT("/tasks/:id", store.UpdateTask)
	e.DELETE("/tasks/:id", store.DeleteTask)

	log.Fatal(e.Start(":3333"))
}

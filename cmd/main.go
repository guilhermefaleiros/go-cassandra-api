package main

import (
	"go-cassandra-api/internal/config"
	httpcontroller "go-cassandra-api/internal/http"
	"go-cassandra-api/internal/user"
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	cfg, err := config.LoadConfig("local")
	if err != nil {
		slog.Error(err.Error())
		return
	}

	session, err := config.NewCassandraSession(cfg)
	if err != nil {
		slog.Error(err.Error())
		return
	}
	defer session.Close()

	userRepository := user.NewCassandraRepository(session)

	userController := httpcontroller.NewUserController(userRepository)

	e := echo.New()

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	userController.Setup(e)

	if err := e.Start(":8080"); err != nil {
		slog.Error("failed to start server", "error", err)
	}
}

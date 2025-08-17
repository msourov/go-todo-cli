package main

import (
	"go-todo-cli/internal/command"
	"go-todo-cli/internal/storage"
	"go-todo-cli/internal/todo"
)

func main() {
	todos := todo.Todos{}
	storage := storage.NewStorage[todo.Todos]("todos.json")
	storage.Load(&todos)
	cmdFlags := command.NewCmdFlags()
	cmdFlags.Execute(&todos)
	storage.Save(todos)
}

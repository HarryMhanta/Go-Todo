package main

import (
	"api/repository"
	"log"
	"net/http"
)

func main() {
	store := repository.NewStore()
	svc := NewTodoService(store)
	api := NewAPI(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos", api.createTodo)
	mux.HandleFunc("GET /todos", api.listTodos)
	mux.HandleFunc("GET /todos/{id}", api.getTodo)
	mux.HandleFunc("PUT /todos/{id}", api.updateTodo)
	mux.HandleFunc("DELETE /todos/{id}", api.deleteTodo)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

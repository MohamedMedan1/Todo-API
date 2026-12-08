package main

import (
	"TodoAPI/internal/database"
	"TodoAPI/internal/handler"
	"TodoAPI/internal/repository"
	"TodoAPI/internal/routes"
	"TodoAPI/internal/service"
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)


func main(){
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	ctx := context.Background()
	
	pool,err := database.NewPostgresPool(ctx)

	if err != nil{
		log.Fatal(err)
	}

	defer pool.Close()

	taskRepo := repository.NewTaskRepository(pool)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskService)

	fmt.Println("Database connected successfully!")
		
	// Routing
	mux := http.NewServeMux()
	routes.RegisterRoutes(mux,taskHandler);

	fmt.Println("Server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

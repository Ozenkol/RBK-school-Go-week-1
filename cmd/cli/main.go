package main

import (
	"fmt"
	"os"

	"github.com/ferrum/cli/internal/handlers"
	"github.com/ferrum/cli/internal/repositories"
	"github.com/ferrum/cli/internal/services"
	"github.com/ferrum/cli/internal/usecases"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: cli <file-path>")
		return
	}
	inputPath := os.Args[1]
	if inputPath == "" {
		fmt.Println("Error: file path cannot be empty")
		return
	}
	
	outputPath := os.Args[2]
	if outputPath == "" {
		fmt.Println("Error: output path cannot be empty")
		return
	}

	// Initialize dependencies
	textRepo := repositories.GetFileRepository()
	textService := services.NewTextProcessor()
	usecase := usecases.NewTextProcessUseCase(textService, textRepo)
	handler := handlers.NewTextProcessHandler(usecase)

	_, err := handler.Handle(inputPath, outputPath)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
}
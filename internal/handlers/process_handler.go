package handlers

import "github.com/ferrum/cli/internal/usecases"

type TextProcessHandler struct {
	usecase *usecases.TextProcessUseCase
}

func NewTextProcessHandler(usecase *usecases.TextProcessUseCase) *TextProcessHandler {
	return &TextProcessHandler{
		usecase: usecase,
	}
}

func (h *TextProcessHandler) Handle(inputPath string, outputPath string) (string, error) {
	req := usecases.TextProcessRequest{
		InputPath:  inputPath,
		OutputPath: outputPath,
	}
	return h.usecase.Execute(req)
}
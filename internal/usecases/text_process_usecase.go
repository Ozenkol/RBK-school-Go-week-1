package usecases

import (
	"github.com/ferrum/cli/internal/repositories"
	"github.com/ferrum/cli/internal/services"
)

type TextProcessUseCase struct {
	textService services.TextProcessingService;
	textRepository repositories.TextRepository
}

type TextProcessRequest struct {
    InputPath string // file path or resource identifier
	OutputPath string // file path or resource identifier
}

func NewTextProcessUseCase(textService services.TextProcessingService, textRepository 	repositories.TextRepository) *TextProcessUseCase {
	return &TextProcessUseCase{
		textService: textService,
		textRepository: textRepository,
	}
}

func (uc *TextProcessUseCase) Execute(req TextProcessRequest) (string, error) {
	// Read input
	inputText, err := uc.textRepository.ReadAll(req.InputPath)
	if err != nil {
		return "", err
	}

	// Process text
	outputText, err := uc.textService.ProcessText(inputText)
	if err != nil {
		return "", err
	}

	uc.textRepository.WriteAll(req.OutputPath, outputText)

	return outputText, nil

}
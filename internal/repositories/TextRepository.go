package repositories

type TextRepository interface {
	ReadAll(path string) (string, error)
	WriteAll(path string, text string) error
}
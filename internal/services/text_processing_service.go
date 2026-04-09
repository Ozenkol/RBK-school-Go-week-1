package services

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

type TextProcessingService interface {
	ProcessText(input string) (string, error)
}

func NewTextProcessor() TextProcessingService {
	p := &processor{
		handlers: make(map[string]CommandHandler),
	}

	p.RegisterHandler("up", transformHandler(strings.ToUpper))
	p.RegisterHandler("low", transformHandler(strings.ToLower))
	p.RegisterHandler("cap", transformHandler(capitalize))
	p.RegisterHandler("hex", convertHandler(16))
	p.RegisterHandler("bin", convertHandler(2))

	return p
}

type processor struct {
	handlers map[string]CommandHandler
}

func (p *processor) RegisterHandler(name string, h CommandHandler) {
	if name == "" {
		panic("empty command name")
	}
	p.handlers[strings.ToLower(name)] = h
}

func (p *processor) ProcessText(input string) (string, error) {
	tokens := p.tokenize(input)
	items, err := p.process(tokens)
	if err != nil {
		return "", err
	}
	return p.assemble(items), nil
}

//////////////////////////////////////////////////////
// PROCESSING
//////////////////////////////////////////////////////

type item struct {
	kind TokenType
	text string
}

func (p *processor) process(tokens []Token) ([]item, error) {
	var items []item
	var wordIdx []int // stack of word indices

	for _, tk := range tokens {
		switch tk.Type {

		case TokenWord:
			items = append(items, item{TokenWord, tk.Value})
			wordIdx = append(wordIdx, len(items)-1)

		case TokenQuote:
			text := tightenSingleQuoteSpacing(tk.Value)
			items = append(items, item{TokenWord, text})
			wordIdx = append(wordIdx, len(items)-1)

		case TokenPunct:
			items = append(items, item{TokenPunct, tk.Value})

		case TokenCommand:
			cmd, err := parseCommand(tk.Value)
			if err != nil {
				continue
			}
			p.applyCommand(&items, wordIdx, cmd)
		}
	}

	return items, nil
}

func (p *processor) applyCommand(items *[]item, wordIdx []int, cmd Command) {
	handler, ok := p.handlers[cmd.Name]
	if !ok || len(wordIdx) == 0 {
		return
	}

	n := min(cmd.Count, len(wordIdx))
	idxs := wordIdx[len(wordIdx)-n:]

	words := make([]string, n)
	for i, idx := range idxs {
		words[i] = (*items)[idx].text
	}

	newWords, err := handler.Apply(words, n)
	if err != nil {
		return
	}

	for i, idx := range idxs {
		if i < len(newWords) {
			(*items)[idx].text = newWords[i]
		}
	}
}

//////////////////////////////////////////////////////
// HANDLERS
//////////////////////////////////////////////////////

type CommandHandler interface {
	Apply(words []string, count int) ([]string, error)
}

type HandlerFunc func([]string, int) ([]string, error)

func (f HandlerFunc) Apply(w []string, c int) ([]string, error) {
	return f(w, c)
}

func transformHandler(fn func(string) string) CommandHandler {
	return HandlerFunc(func(words []string, _ int) ([]string, error) {
		out := make([]string, len(words))
		for i, w := range words {
			out[i] = fn(w)
		}
		return out, nil
	})
}

func convertHandler(base int) CommandHandler {
	return HandlerFunc(func(words []string, _ int) ([]string, error) {
		out := make([]string, len(words))
		for i, w := range words {
			v, err := strconv.ParseInt(strings.TrimPrefix(strings.ToLower(w), "0x"), base, 64)
			if err != nil {
				out[i] = w
				continue
			}
			out[i] = strconv.FormatInt(v, 10)
		}
		return out, nil
	})
}

//////////////////////////////////////////////////////
// TOKENIZER
//////////////////////////////////////////////////////

type TokenType int

const (
	TokenWord TokenType = iota
	TokenCommand
	TokenPunct
	TokenQuote
)

type Token struct {
	Type  TokenType
	Value string
}

func (p *processor) tokenize(s string) []Token {
	var out []Token
	rs := []rune(s)

	for i := 0; i < len(rs); {
		r := rs[i]

		if unicode.IsSpace(r) {
			i++
			continue
		}

		if r == '\'' {
			j := i + 1
			for j < len(rs) && rs[j] != '\'' {
				j++
			}
			out = append(out, Token{TokenQuote, string(rs[i:min(j+1, len(rs))])})
			i = j + 1
			continue
		}

		if r == '(' {
			j := i + 1
			for j < len(rs) && rs[j] != ')' {
				j++
			}
			out = append(out, Token{TokenCommand, string(rs[i:min(j+1, len(rs))])})
			i = j + 1
			continue
		}

		if isPunct(r) {
			j := i
			for j < len(rs) && isPunct(rs[j]) {
				j++
			}
			out = append(out, Token{TokenPunct, string(rs[i:j])})
			i = j
			continue
		}

		j := i
		for j < len(rs) && !unicode.IsSpace(rs[j]) && !isPunct(rs[j]) && rs[j] != '(' && rs[j] != '\'' {
			j++
		}
		out = append(out, Token{TokenWord, string(rs[i:j])})
		i = j
	}

	return out
}

func isPunct(r rune) bool {
	return strings.ContainsRune(".,!?;:", r)
}

//////////////////////////////////////////////////////
// COMMAND PARSER
//////////////////////////////////////////////////////

type Command struct {
	Name  string
	Count int
}

func parseCommand(raw string) (Command, error) {
	raw = strings.Trim(raw, "()")
	parts := strings.Split(raw, ",")

	cmd := Command{Name: strings.ToLower(strings.TrimSpace(parts[0])), Count: 1}

	if len(parts) > 1 {
		n, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err == nil && n > 0 {
			cmd.Count = n
		}
	}

	return cmd, nil
}

//////////////////////////////////////////////////////
// ASSEMBLER
//////////////////////////////////////////////////////

func (p *processor) assemble(items []item) string {
	var parts []string

	for _, it := range items {
		switch it.kind {
		case TokenWord:
			parts = append(parts, it.text)
		case TokenPunct:
			if len(parts) > 0 {
				parts[len(parts)-1] += it.text
			}
		}
	}

	for i := range parts {
		parts[i] = tightenSingleQuoteSpacing(parts[i])
	}

	parts = fixArticles(parts)

	return strings.Join(parts, " ")
}

//////////////////////////////////////////////////////
// HELPERS
//////////////////////////////////////////////////////

func capitalize(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	return string(unicode.ToUpper(r[0])) + strings.ToLower(string(r[1:]))
}

var quoteRe = regexp.MustCompile(`'\s*(.*?)\s*'`)

func tightenSingleQuoteSpacing(s string) string {
	return quoteRe.ReplaceAllString(s, `'$1'`)
}

func fixArticles(parts []string) []string {
	for i := 0; i < len(parts)-1; i++ {
		if strings.EqualFold(parts[i], "a") {
			if startsWithVowelOrH(parts[i+1]) {
				if unicode.IsUpper(rune(parts[i][0])) {
					parts[i] = "An"
				} else {
					parts[i] = "an"
				}
			}
		}
	}
	return parts
}

func startsWithVowelOrH(s string) bool {
	if s == "" {
		return false
	}
	r := unicode.ToLower([]rune(s)[0])
	return strings.ContainsRune("aeiouh", r)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
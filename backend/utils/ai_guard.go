package utils

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

func SanitizeAIPrompt(input string, maxChars int) (string, error) {
	cleaned := strings.TrimSpace(input)
	if cleaned == "" {
		return "", errors.New("input tidak boleh kosong")
	}

	cleaned = strings.Join(strings.Fields(cleaned), " ")

	if utf8.RuneCountInString(cleaned) > maxChars {
		return "", errors.New("input terlalu panjang")
	}

	return  cleaned, nil
}

func NewAIContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, 15*time.Second)
}

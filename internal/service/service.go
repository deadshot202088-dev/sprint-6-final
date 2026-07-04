package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrEmptyData = errors.New("service: no data to convert")

func Convert(data string) (string, error) {
	trimmed := strings.TrimSpace(data)
	if trimmed == "" {
		return "", ErrEmptyData
	}

	if isMorseCode(trimmed) {
		return morse.ToText(trimmed), nil
	}

	return morse.ToMorse(trimmed), nil
}

func isMorseCode(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool {
		switch r {
		case '.', '-', ' ', '\t', '\n', '\r':
			return false
		default:
			return true
		}
	})
}

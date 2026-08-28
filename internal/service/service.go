package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorseCode(s string) bool {
	trimmed := strings.Trim(s, ".- \n")
	return trimmed == ""
}

func Convert(data string) (string, error) {
	if data == "" {
		return "", errors.New("пустое сообщение")
	}
	if isMorseCode(data) {
		return morse.ToText(data), nil
	}
	return morse.ToMorse(data), nil
}

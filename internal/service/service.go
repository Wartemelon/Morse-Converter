package service

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(input string) (string, error) {
	if len(strings.TrimSpace(input)) == 0 {
		return "", fmt.Errorf("empty input")
	}

	if len(strings.Trim(input, ".- ")) == 0 {
		return morse.ToText(input), nil
	} else {
		for _, symb := range input {
			if _, ok := morse.DefaultMorse[unicode.ToUpper(symb)]; !ok {
				return "", fmt.Errorf("no encoding for %q", symb)
			}
		}
		return morse.ToMorse(input), nil
	}
}
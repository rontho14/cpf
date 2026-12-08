package main

import (
	"errors"
	"fmt"
	"strings"
)

func cpf(cpf string) {
	for _, r := range cpf {
		fmt.Println(string(r))
	}
}

func validate(cpf string) (string, error) {
	formatError := errors.New("invalid format")

	// checks if too big
	if len(cpf) > 14 {
		return "", formatError
	}

	// checks if its a formatted cpf and removes special characters
	if string(cpf[3]) == "." && string(cpf[7]) == "." && string(cpf[11]) == "-" {
		cpf = strings.ReplaceAll(cpf, ".", "")
		cpf = strings.ReplaceAll(cpf, "-", "")
	}

	prev := 0
	count := 0

	for n, v := range cpf {
		if v < '1' || v > '9' {
			return "", errors.New("Non numeric values")
		}
		if n != 0 && int(v) == prev {
			count++
		}
		prev = int(v)
		if count == 10 {
			return "", errors.New("All equal not allowed")
		}
	}

	if len(cpf) != 11 {
		return "", formatError
	}

	return cpf, nil
}

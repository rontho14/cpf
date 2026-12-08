package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func cpf(cpf string) {
	for _, r := range cpf {
		fmt.Println(string(r))
	}
}

func runeToInt(x rune) int {
	return int(x) - 48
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
		if v < '0' || v > '9' {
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

	x := cpf[:9]
	w := 10
	sum := 0
	d1 := 0
	d2 := 0

	for _, v := range x {
		p := runeToInt(v) * w
		sum += p
		w--
	}

	r := sum % 11

	if r == 0 || r == 1 {
		d1 = 0
	} else {
		d1 = 11 - r
	}
	x += strconv.Itoa(d1)

	w = 11
	sum = 0
	for _, v := range x {
		p := runeToInt(v) * w
		sum += p
		w--
	}

	r = sum % 11

	if r == 0 || r == 1 {
		d2 = 0
	} else {
		d2 = 11 - r
	}
	x += strconv.Itoa(d2)

	if cpf == x {
		return "Valid", nil
	} else {
		return "", errors.New("CPF Not Valid!")
	}
}

package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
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
	if len(cpf) > 2 && len(cpf) > 6 && len(cpf) > 10 {
		if string(cpf[3]) == "." && string(cpf[7]) == "." && string(cpf[11]) == "-" {
			cpf = strings.ReplaceAll(cpf, ".", "")
			cpf = strings.ReplaceAll(cpf, "-", "")
		}
	} else {
		return "", formatError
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

	x := digit(cpf)

	if cpf == x {
		return "Valid", nil
	} else {
		return "", errors.New("CPF Not Valid!")
	}
}

func digit(cpf string) string {
	w := 10
	x := cpf[:9]
	for range 2 {
		d := 0
		sum := 0
		for _, v := range x {
			p := runeToInt(v) * w
			sum += p
			w--
		}
		r := sum % 11
		if r > 1 {
			d = 11 - r
		}
		x += strconv.Itoa(d)
		w = 11
	}
	return x
}

func generate() string {
	cpf := ""
	var builder strings.Builder
	for range 9 {
		n := rand.IntN(10)
		builder.WriteString(strconv.Itoa(n))
	}
	cpf = builder.String()
	cpf = digit(cpf)
	return cpf[0:3] + "." + cpf[3:6] + "." + cpf[6:9] + "-" + cpf[9:11]
}

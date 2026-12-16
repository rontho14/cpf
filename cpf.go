package main

import (
	"errors"
	"math/rand/v2"
	"strconv"
	"strings"
)

func runeToInt(r rune) int {
	return int(r) - 48
}

func format(cpf string) string {
	if len(cpf) > 12 && len(cpf) <= 14 {
		if string(cpf[3]) == "." && string(cpf[7]) == "." && string(cpf[11]) == "-" {
			cpf = strings.ReplaceAll(cpf, ".", "")
			cpf = strings.ReplaceAll(cpf, "-", "")
		}
	}
	return cpf
}

func validate(cpf string) (string, error) {
	invalidError := errors.New("Invalid")
	malformedError := errors.New("Malformed")

	// checks if its a formatted cpf and removes special characters
	cpf = format(cpf)

	prev := 0
	count := 0

	for n, v := range cpf {
		if v < '0' || v > '9' {
			return "", malformedError
		}
		if n != 0 && int(v) == prev {
			count++
		}
		prev = int(v)
		if count == 10 {
			return "", errors.New("All equal not valid")
		}
	}

	if len(cpf) != 11 {
		return "", malformedError
	}

	x := digit(cpf)

	if cpf == x {
		return "Valid", nil
	} else {
		return "", invalidError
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
	return prettify(cpf)
}

func prettify(cpf string) string {
	return cpf[0:3] + "." + cpf[3:6] + "." + cpf[6:9] + "-" + cpf[9:11]
}

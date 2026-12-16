package main

import (
	"fmt"
	"os"
)

func main() {
	usageLine := "To use the CPF CLI, run either validate (cpf) or generate"
	if len(os.Args) < 2 {
		fmt.Println("No command")
		fmt.Println(usageLine)
		e()
	} else if len(os.Args) < 4 {
		switch os.Args[1] {
		case "generate":
			if len(os.Args) > 2 {
				fmt.Println(usageLine)
				e()
			}
			fmt.Println(generate())
		case "validate":
			if len(os.Args) != 3 {
				fmt.Println("missing CPF")
				fmt.Println(usageLine)
				e()
			} else {
				cpf, err := validate(os.Args[2])
				if err != nil {
					fmt.Println(err)
					err := err.Error()
					switch err {
					case "Malformed":
						fmt.Println("CPF is malformed, the expected format is 123.456.789-10 or 12345678910")
						e()
					case "Invalid":
						cpf = format(os.Args[2])
						correct := digit(cpf)
						fmt.Println("CPF digits are incorrect, the correct number is: ", prettify(correct))
						e()
					case "All equal not valid":
						e()
					}
				} else {
					fmt.Println(cpf)
				}
			}
		default:
			fmt.Println(usageLine)
			e()
		}
	} else {
		fmt.Println("Too many arguments")
		fmt.Println(usageLine)
		e()
	}
}

func e() {
	os.Exit(1)
}

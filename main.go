package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Not enough arguments")
	} else if len(os.Args) < 4 {
		switch os.Args[1] {
		case "generate":
			fmt.Println(generate())
		case "validate":
			if len(os.Args) != 3 {
				fmt.Println("Incorrect format")
			} else {
				cpf, err := validate(os.Args[2])
				if err != nil {
					fmt.Println(err)
				} else {
					fmt.Println(cpf)
				}
			}
		default:
			fmt.Println("Use either generate or validate")
		}
	} else {
		fmt.Println("Too many arguments")
	}
}

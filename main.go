package main

import "fmt"

func main() {
	ini := "00000000191"
	cpf, err := validate(ini)
	if err != nil {
		fmt.Println("error: ", err)
	} else {
		fmt.Println(ini + "\n")
		fmt.Println(cpf)
	}
}

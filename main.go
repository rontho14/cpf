package main

import "fmt"

func main() {
	ini := "11111111111"
	cpf, err := validate(ini)
	if err != nil {
		fmt.Println("error: ", err)
	} else {
		fmt.Println(ini + "\n")
		fmt.Println(cpf)
	}
}

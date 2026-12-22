package main

import (
"fmt"
"modulo/auxiliar"
"github.com/badoux/checkmail"

)


func main() {
	fmt.Println("Do main")
	auxiliar.Escrever()


	erro:= checkmail.ValidateFormat("lucasdec@gmail.com")

	fmt.Println(erro)
}
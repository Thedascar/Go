package main

import "fmt"


type usuario struct{
	nome string
	idade int8
	endereco endereco

}

type endereco struct 
{
	logradouro string
	numero int8
}

func main() {
	
	var u usuario
	u.nome = "Lucas"
	u.idade = 32
	fmt.Println(u)

	end := endereco{"a",22}

	u2 := usuario{"Liz",3,end,}

	fmt.Println(u2, "AAAAAAAAAAAAAAAAAAAa")

	u3 := usuario{idade: 21}

	fmt.Println(u3)

}
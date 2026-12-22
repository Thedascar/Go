package main

import (
	"errors"
	"fmt"
)

func main() {
	// int,int8,int16,int32,int64
	var numero int = 100
	fmt.Println(numero)
	// int sem sinal uint,uint16,uint32,uint64
	var numero2 uint = 100
	fmt.Println(numero2)

	//float32,float64
	var numero3 float32 = 156.789
	fmt.Println(numero3)

	var txt string = "texto"
	fmt.Println(txt)


	char := 'A'

	fmt.Println(char)

	var booleano1 bool
	fmt.Println(booleano1)

	var erro error = errors.New("errro total")
	fmt.Println(erro)
}
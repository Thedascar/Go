package main

import "fmt"

func main() {
	// + - * %
	
	var n1 int16 = 50
	var n2 int16 = 35

	var soma int16 = n1 + n2
	fmt.Println(soma)


	var va string = "Lucas"
	fmt.Println(va)
 
	fmt.Println(1>2)
	fmt.Println(1>=2)
	fmt.Println(1==2)
	fmt.Println(1!=2)

	fmt.Println(false && true)
	fmt.Println(true || false)
	fmt.Println(!true)

	n3 := 3
	n3++
	fmt.Println(n3)
	n3--
	fmt.Println(n3)
	n3 *= 3
	fmt.Println(n3)

	
}
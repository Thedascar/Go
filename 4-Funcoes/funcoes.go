package main

import "fmt"

func somar(a int, b int) int {
	return a + b
}

func calculosMatematicos(a int,b int) (int,int)  {
	soma := a + b
	sub := a - b
	return soma , sub
}
func main() {
	res := somar(5,3)
	fmt.Println(res)

	res2, res3 := calculosMatematicos(5,3)
    res4, _ := calculosMatematicos(5,3)
	fmt.Println(res2,res3)

	fmt.Println(res4)


}
package main
import "fmt"


type pessoa struct{
	nome string
	sobrenome string
	idade int
	altura float32

}

type estudante struct{
	pessoa
	curso string
	faculdade string
}

func main()  {
	
	p1 := pessoa{"Lucas","Ramon",20,1.65}
	p2est := estudante{p1,"eng software","unifateb"}
	fmt.Println(p2est.nome)
}
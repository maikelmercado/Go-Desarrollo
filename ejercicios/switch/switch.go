package main

import (
	"fmt"
	"runtime"
)

//DECLARACION SWITCH TOMAR UNA DECION BASADA EN UNA EXPRESION
	func main(){

		os := runtime.GOOS //paquete runtime goos en que sistema oerativo se esta ejecutando
		switch os { //expresion que evalua
			case "windows":
				fmt.Println("Go Run -> Windows")
			case "linux":
				fmt.Println("Go Run -> Linux")
			case "mac":
				fmt.Println("Go Run -> Mac")
			default:
				fmt.Println("otro os")
				
			}

//BUCLE FOR ESTRUCTURA ADE CONTROL REPETITIVA
			i := 5
			for i <= 10{
				fmt.Println(i)
				i++
			}

			for a :=1; a <=10; a++{ // bucle inicializacion, condicion, incremento
				fmt.Println(a)
				//if a == 8{
				//	continue
				if a == 9{
					break
				//}
			}

		}
	}
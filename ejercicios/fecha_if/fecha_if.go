package main

//DECLARACION IF ELSE JUEGO DONDE 

import (
	"fmt"
	"time"
)

func main() {
	t:= time.Now() //metodo tiempo actual
	hora := t.Hour() //hora actual

	if hora < 12 {
			fmt.Println("Mañana")
		}else if hora < 17 {
			fmt.Println("tarde")
		}else{
			fmt.Println("Noche")
	}	
	
	//simplificar
	if y :=time.Now(); y.Hour() < 12 {
			fmt.Println("Mañanaa")
		}else if y.Hour() < 17 {
			fmt.Println("tardee")
		}else{
			fmt.Println("Nochee")
		}	
	}

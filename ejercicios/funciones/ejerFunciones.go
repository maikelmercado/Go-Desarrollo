package main
 import
	"fmt"
 //DECLARAR FUNCIONES AGRUPAR INSTRUCCIONES SE PUEDEN LLAMAR DE OTRA PARTE DE LA APP
 //AYUDA A MODULAIZAR PARA NO REPETIR

	func main(){
		
		hello()
		hola("alex")


		//FUNCION QUE RETORNA VALORES
		saludo := retorna ("retornandondod")
		fmt.Println(saludo)

		retornooo := solo("devolviend")
		fmt.Println(retornooo)
	
	
		//CALCULAR 
		sum, mul := cal (4, 5)
		fmt.Println("la suma es:", sum)
		fmt.Println("la mul es:", mul)		
	}

		func hello (){
			fmt.Println("hola desde la funcion")
		}


	//RECIBE PARAMETRO

		func hola (name string){
			fmt.Println("hola," + name)
		}

	//FUNCION QUE RETORNA VALORES

		func retorna (nam string) string{
			return "hola hola," + nam
		}

		func solo (sola string) string{
			return "podemos" + sola
		}


	//CALCULAR 
		func cal (a,b int)(int, int){
			sum := a + b
			mul := a * b
			return sum, mul
		}
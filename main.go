package main

import (
	"fmt"
	"math"
	"strconv"
	"rsc.io/quote"
	"time"
	
) //importar un paquete biblioteca de go fmt entradas y salidas de datos

func main() { //Funcion main
    fmt.Println("¡Ya estoy programando en Go dentro de un contenedor!") //mostrar datos en terminal
	fmt.Println(quote.Hello())


//                     VARIABLES   
	//DECLARACION DE VARIABLES 
	var firstName, lastName string
	var age int

	firstName = "maik"
	lastName = "Mercado"
	age = 30

	fmt.Println(firstName,lastName,age)


//OTRA FORMA DE DECLARAR VARIABLES 
	var (
		nombre string = "alejandro"
		apellido string = "Mesa"
		edad int = 31
	)
	fmt.Println(nombre,apellido,edad)


//OTRA FORMA DE DECLARAR VARIABLES

	var nOmbre, aPellido, eDad = "jose","Perez", 32

	fmt.Println(nOmbre,aPellido,eDad)

	//OTRA FORMA DE DECLARAR VARIABLES: := SOLO DENTRO DE LA FUNCION 
	noMbre, apEllido :=  "jose","Perez"
	edAd := 32
	fmt.Println(noMbre, apEllido, edAd )


	fmt.Println(Pi)
	fmt.Println(x,y,z,w)
	fmt.Println(viernes)

//Tipos de datos basicos

	var interger uint = 127
	var float float64 = 23.9


	fmt.Println(interger, float)
	fmt.Println(math.MaxFloat64)

//BOOLEAN

	var boole bool = false

	fmt.Println(boole)

// al reves saltar "" /n salto de linea

//CONVERSIONES DE DATOS - EXPLICITAS

	var interger16 int16 = 50
	var interger64 int64 = 100

	fmt.Println(int64(interger16) + interger64)

// DE UN STING A UN ENTERO

	s := "100"
	// variable que va guardar, _ se deja como nulo PAQUETE Y FUNCION ATOI devuelve dos valores = TRANSFORMA STRING A ENTERO
	i, _ := strconv.Atoi(s)

	fmt.Println(i + i)



//Paquete Fmt

	name := "Maik"
	agei := 28

	fmt.Printf("mi nombre es %s y tengo %d años.\n", name, agei) //caracteres %s sting %d Entero %v cuando no se sabe que tipo de dato es 


// ingresando datos 
	var nombrE string
	var edadd int

	fmt.Print("ingrese su nombre : ")
	fmt.Scan(&nombrE)
	fmt.Print("su edad : ")
	fmt.Scan(&edadd)

// OPERACIONES ARITMETICAS

	a := 10
	b := 20
	b++

	fmt.Println(a + b)

// PAQUETE MATH FUNCIONES NUMERICOS OPERACIONES MATEMATICAS
	fmt.Println(math.Sqrt(64)) //saca la raiz cuadrada de 64
	fmt.Println(math.Cbrt(27)) //saca el cuvico











//      DECLARACION DE CONSTANTE

	const Pi = 3.14

	const (
		x = 200
		y =010100 // Binario
		z = 0o12 //ocatal
		w = 0xFF //hexadecimal
	)

	const (
		lunes = iota + 1
		martes
		miercoles
		jueves 
		viernes
		sabado
		domingo
	)






//go mod init Go-Desarrollo : INICIAR EL PROYECTO
//go run main.go EJECUTAR EL CODIGO
//go get rsc.io/quote :PAQUETE LIBRERIA


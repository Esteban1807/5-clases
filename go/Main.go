package main

import "fmt"

func main() {
	// Moto eléctrica
	ewe := NuevaMotoElectrica("EWE", "Spark")
	ewe.mostrarInfo()
	fmt.Println("----------------")
	ewe.encenderMotor()
	fmt.Println("----------------")
	ewe.acelerar()
	ewe.frenar()
	ewe.acelerar()
	ewe.frenar()
	ewe.mostrarInfo()
	fmt.Println("----------------")
	ewe.cargarBateria(30)
	ewe.mostrarInfo()
	fmt.Println("----------------")
	fmt.Println("----------------")

	// Carro
	ferrari := NuevoCarro("Ferrari", "F100", false)
	ferrari.mostrarInfo()
	fmt.Println("----------------")
	ferrari.acelerar()
	ferrari.frenar()
	fmt.Println("----------------")
	ferrari.tanquear(10)
	fmt.Println("----------------")
	fmt.Println("----------------")

	// Avión
	boeing := NuevoAvion("Avianca", "Boeing", "747")
	boeing.mostrarInfo()
	fmt.Println("----------------")
	boeing.despegar()
	boeing.aterrizar()
	boeing.tanquear(150)
	fmt.Println("----------------")
	fmt.Println("----------------")

	// Barco
	disney := NuevoBarco("Bavaria", "C50")
	disney.mostrarInfo()
	fmt.Println("----------------")
	disney.zarpar()
	disney.anclar()
	disney.tanquear(50)
	fmt.Println("----------------")
	fmt.Println("----------------")

	// Helicóptero
	airbus := NuevoHelicoptero("Airbus", "H125")
	airbus.mostrarInfo()
	fmt.Println("----------------")
	airbus.despegar()
	airbus.aterrizar()
	airbus.tanquear(50)
	fmt.Println("----------------")
	fmt.Println("----------------")
}
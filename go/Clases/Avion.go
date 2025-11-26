package main

import "fmt"

type Avion struct {
	VehiculoAereo
	combustible int
	motor       *MotorCombustion
	aerolinea   string
}

func NuevoAvion(aerolinea, marca, modelo string) *Avion {
	return &Avion{
		VehiculoAereo: NuevoVehiculoAereo(marca, modelo),
		combustible:   500,
		motor:         NuevoMotorCombustion(300),
		aerolinea:     aerolinea,
	}
}

func (a *Avion) tanquear(litros int) {
	fmt.Println("El avión ha echado combustible")
	a.combustible += litros
}

func (a *Avion) despegar() {
	fmt.Println("El avión despega")
	a.combustible -= 120
}

func (a *Avion) aterrizar() {
	fmt.Println("El avión aterrizó")
}

func (a *Avion) mostrarInfo() {
	fmt.Printf("El avión es %s %s de la aerolínea %s\n", a.marca, a.modelo, a.aerolinea)
}
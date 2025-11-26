package main

import "fmt"

type Helicoptero struct {
	VehiculoAereo
	combustible int
	motor       *MotorCombustion
}

func NuevoHelicoptero(marca, modelo string) *Helicoptero {
	return &Helicoptero{
		VehiculoAereo: NuevoVehiculoAereo(marca, modelo),
		combustible:   150,
		motor:         NuevoMotorCombustion(50),
	}
}

func (h *Helicoptero) tanquear(litros int) {
	fmt.Println("El helicóptero ha tanqueado")
	h.combustible += litros
}

func (h *Helicoptero) despegar() {
	fmt.Println("*Giran hélices*")
	h.combustible -= 3
}

func (h *Helicoptero) aterrizar() {
	fmt.Println("El helicóptero ha aterrizado")
}

func (h *Helicoptero) mostrarInfo() {
	fmt.Printf("El helicóptero es %s %s\n", h.marca, h.modelo)
}
package main

import "fmt"

type MotorElectrico struct {
	velMax int
}

func NuevoMotorElectrico(velMax int) *MotorElectrico {
	return &MotorElectrico{velMax: velMax}
}

func (m *MotorElectrico) encender() {
	fmt.Println("Esto porque no suena?")
}

func (m *MotorElectrico) apagar() {
	fmt.Println("Sigue encendido?")
}

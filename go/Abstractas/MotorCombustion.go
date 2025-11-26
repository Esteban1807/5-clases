package main

import "fmt"

type MotorCombustion struct {
	velMax int
}

func NuevoMotorCombustion(velMax int) *MotorCombustion {
	return &MotorCombustion{velMax: velMax}
}

func (m *MotorCombustion) encender() {
	fmt.Println("El motor hace vrooooom")
}

func (m *MotorCombustion) apagar() {
	fmt.Println("*silencio*")
}

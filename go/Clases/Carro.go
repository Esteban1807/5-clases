package main

import "fmt"

type Carro struct {
	VehiculoTerrestre
	combustible   int
	cuatroPuertas bool
	motor         *MotorCombustion
}

func NuevoCarro(marca, modelo string, puertas bool) *Carro {
	return &Carro{
		VehiculoTerrestre: NuevoVehiculoTerrestre(marca, modelo),
		combustible:       15,
		cuatroPuertas:     puertas,
		motor:             NuevoMotorCombustion(220),
	}
}

func (c *Carro) tanquear(litros int) {
	fmt.Println("El carro ha tanqueado")
	c.combustible += litros
}

func (c *Carro) encenderMotor() {
	c.motor.encender()
}

func (c *Carro) acelerar() {
	fmt.Println("Guatatatata tsuutututu")
	c.combustible -= 3
}

func (c *Carro) frenar() {
	fmt.Println("El carro ha frenado")
}

func (c *Carro) mostrarInfo() {
	fmt.Printf("El carro es %s %s", c.marca, c.modelo)
	if !c.cuatroPuertas {
		fmt.Println(" y es dos puertas")
	} else {
		fmt.Println(" y es cuatro puertas")
	}
}
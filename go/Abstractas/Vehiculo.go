package main

import "fmt"

type Vehiculo struct {
	marca  string
	modelo string
}

func NuevoVehiculo(marca, modelo string) Vehiculo {
	return Vehiculo{
		marca:  marca,
		modelo: modelo,
	}
}

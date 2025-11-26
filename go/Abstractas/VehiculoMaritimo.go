package main

import "fmt"

type VehiculoMaritimo struct {
	Vehiculo
}

func NuevoVehiculoMaritimo(marca, modelo string) VehiculoMaritimo {
	return VehiculoMaritimo{
		Vehiculo: NuevoVehiculo(marca, modelo),
	}
}

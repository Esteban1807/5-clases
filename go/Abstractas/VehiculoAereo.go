package main

import "fmt"

type VehiculoAereo struct {
	Vehiculo
}

func NuevoVehiculoAereo(marca, modelo string) VehiculoAereo {
	return VehiculoAereo{
		Vehiculo: NuevoVehiculo(marca, modelo),
	}
}
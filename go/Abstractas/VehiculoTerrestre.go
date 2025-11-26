package main

import "fmt"

type VehiculoTerrestre struct {
	Vehiculo
}

func NuevoVehiculoTerrestre(marca, modelo string) VehiculoTerrestre {
	return VehiculoTerrestre{
		Vehiculo: NuevoVehiculo(marca, modelo),
	}
}

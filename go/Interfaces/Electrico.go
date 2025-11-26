package main

import "fmt"

type Electrico interface {
	cargarBateria(porcentaje int)
}
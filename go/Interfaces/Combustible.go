package main

import "fmt"

type Combustible interface {
	tanquear(litros int)
}
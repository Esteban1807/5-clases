package main

import "fmt"

type Conducible interface {
	encenderMotor()
	acelerar()
	frenar()
}

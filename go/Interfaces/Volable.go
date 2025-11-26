package main

import "fmt"

type Volable interface {
	despegar()
	aterrizar()
}
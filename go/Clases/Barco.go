type Barco struct {
	VehiculoMaritimo
	combustible int
	motor       *MotorCombustion
}

func NuevoBarco(marca, modelo string) *Barco {
	return &Barco{
		VehiculoMaritimo: NuevoVehiculoMaritimo(marca, modelo),
		combustible:      200,
		motor:            NuevoMotorCombustion(50),
	}
}

func (b *Barco) tanquear(litros int) {
	fmt.Println("El barco ha echado combustible")
	b.combustible += litros
}

func (b *Barco) zarpar() {
	fmt.Println("BUUUUUUUUUUUUUUUUU")
	b.combustible -= 50
}

func (b *Barco) anclar() {
	fmt.Println("El barco ha sido anclado")
}

func (b *Barco) mostrarInfo() {
	fmt.Printf("El barco es %s %s\n", b.marca, b.modelo)
}

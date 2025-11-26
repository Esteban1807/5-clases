package main

import "fmt"

type MotoElectrica struct {
	VehiculoTerrestre
	bateria int
	motor   *MotorElectrico
}

func NuevaMotoElectrica(marca, modelo string) *MotoElectrica {
	return &MotoElectrica{
		VehiculoTerrestre: NuevoVehiculoTerrestre(marca, modelo),
		bateria:           100,
		motor:             NuevoMotorElectrico(60),
	}
}

func (m *MotoElectrica) cargarBateria(porcentaje int) {
	if m.bateria == 100 {
		fmt.Println("La moto ya está cargada")
	} else if m.bateria+porcentaje == 100 {
		fmt.Println("La moto ha cargado", porcentaje)
		m.bateria += porcentaje
		fmt.Println("La carga está completa")
	} else if m.bateria+porcentaje <= 100 {
		fmt.Println("La moto ha cargado", porcentaje)
		m.bateria += porcentaje
		fmt.Println("La moto ha cargado hasta", m.bateria)
	} else {
		fmt.Println("La moto ha cargado", (m.bateria+porcentaje-100), "de más")
		m.bateria = 100
	}
}

func (m *MotoElectrica) encenderMotor() {
	m.motor.encender()
}

func (m *MotoElectrica) acelerar() {
	fmt.Println("La moto ha acelerado")
	m.bateria -= 10
}

func (m *MotoElectrica) frenar() {
	fmt.Println("La moto ha frenado")
}

func (m *MotoElectrica) mostrarInfo() {
	fmt.Printf("La moto eléctrica %s %s tiene %d%% de batería\n", m.marca, m.modelo, m.bateria)
}
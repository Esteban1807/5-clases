class Carro extends VehiculoTerrestre {
    constructor(marca, modelo, puertas) {
        super(marca, modelo);

        this.combustible = 15;
        this.cuatroPuertas = puertas;
        this.motor = new MotorCombustion(220);
    }

    tanquear(litros) {
        console.log("El carro ha tanqueado");
        this.combustible += litros;
    }

    encenderMotor() {
        this.motor.encender();
    }

    acelerar() {
        console.log("Guatatatata tsuutututu");
        this.combustible -= 3;
    }

    frenar() {
        console.log("El carro ha frenado");
    }

    mostrarInfo() {
        console.log("El carro es " + this.marca + " " + this.modelo);
        
        if (!this.cuatroPuertas) {
            console.log("Y es dos puertas");
        } else {
            console.log("Y es cuatro puertas");
        }
    }
}

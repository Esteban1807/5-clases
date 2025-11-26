class MotoElectrica extends VehiculoTerrestre {
    constructor(marca, modelo) {
        super(marca, modelo);

        this.bateria = 100;
        this.motor = new MotorElectrico(60);
    }

    cargarBateria(porcentaje) {
        if (this.bateria === 100) {
            console.log("La moto ya está cargada");
        }
        else if (this.bateria + porcentaje === 100) {
            console.log("La moto ha cargado " + porcentaje);
            this.bateria += porcentaje;
            console.log("La carga está completa");
        }
        else if (this.bateria + porcentaje <= 100) {
            console.log("La moto ha cargado " + porcentaje);
            this.bateria += porcentaje;
            console.log("La moto ha cargado hasta " + this.bateria);
        }
        else {
            console.log("La moto ha cargado " + (this.bateria + porcentaje - 100) + " de más");
            this.bateria = 100;
        }
    }

    encenderMotor() {
        this.motor.encender();
    }

    acelerar() {
        console.log("La moto ha acelerado");
        this.bateria -= 10;
    }

    frenar() {
        console.log("La moto ha frenado");
    }

    mostrarInfo() {
        console.log(
            "La moto eléctrica " + this.marca + " " + this.modelo +
            " tiene " + this.bateria + "% de batería"
        );
    }
}

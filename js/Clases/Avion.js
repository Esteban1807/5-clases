class Avion extends VehiculoAereo {
    constructor(aerolinea, marca, modelo) {
        super(marca, modelo);

        this.combustible = 500;
        this.motor = new MotorCombustion(300);
        this.aerolinea = aerolinea;
    }

    tanquear(litros) {
        console.log("El avión ha echado combustible");
        this.combustible += litros;
    }

    despegar() {
        console.log("El avión despega");
        this.combustible -= 120;
    }

    aterrizar() {
        console.log("El avión aterrizó");
    }

    mostrarInfo() {
        console.log(
            "El avión es " + this.marca + " " + this.modelo + " de la aerolínea " + this.aerolinea
        );
    }
}

class Helicoptero extends VehiculoAereo {
    constructor(marca, modelo) {
        super(marca, modelo);

        this.combustible = 150;
        this.motor = new MotorCombustion(50);
    }

    tanquear(litros) {
        console.log("El helicóptero ha tanqueado");
        this.combustible += litros;
    }

    despegar() {
        console.log("*Giran hélices*");
        this.combustible -= 3;
    }

    aterrizar() {
        console.log("El helicóptero ha aterrizado");
    }

    mostrarInfo() {
        console.log("El helicóptero es " + this.marca + " " + this.modelo);
    }
}

class Barco extends VehiculoMaritimo {
    constructor(marca, modelo) {
        super(marca, modelo);

        this.combustible = 200;
        this.motor = new MotorCombustion(50);
    }

    tanquear(litros) {
        console.log("El barco ha echado combustible");
        this.combustible += litros;
    }

    zarpar() {
        console.log("BUUUUUUUUUUUUUUUUU");
        this.combustible -= 50;
    }

    anclar() {
        console.log("El barco ha sido anclado");
    }

    mostrarInfo() {
        console.log("El barco es " + this.marca + " " + this.modelo);
    }
}

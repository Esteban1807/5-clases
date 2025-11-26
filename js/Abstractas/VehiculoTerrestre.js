class VehiculoTerrestre extends Vehiculo {
    constructor(marca, modelo) {
        super(marca, modelo);
    }

    encenderMotor() {
        throw new Error("El método encenderMotor() debe ser implementado por la subclase");
    }

    acelerar() {
        throw new Error("El método acelerar() debe ser implementado por la subclase");
    }

    frenar() {
        throw new Error("El método frenar() debe ser implementado por la subclase");
    }
}

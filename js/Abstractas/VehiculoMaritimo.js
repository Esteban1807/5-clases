class VehiculoMaritimo extends Vehiculo {
    constructor(marca, modelo) {
        super(marca, modelo);
    }

    zarpar() {
        throw new Error("El método zarpar() debe ser implementado por la subclase");
    }

    anclar() {
        throw new Error("El método anclar() debe ser implementado por la subclase");
    }
}

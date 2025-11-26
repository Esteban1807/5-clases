class VehiculoAereo extends Vehiculo {
    constructor(marca, modelo) {
        super(marca, modelo);
    }

    despegar() {
        throw new Error("El método despegar() debe ser implementado por la subclase");
    }

    aterrizar() {
        throw new Error("El método aterrizar() debe ser implementado por la subclase");
    }
}

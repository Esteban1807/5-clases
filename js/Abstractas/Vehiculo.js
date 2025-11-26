class Vehiculo {
    constructor(marca, modelo) {
        this.marca = marca;
        this.modelo = modelo;
    }

    mostrarInfo() {
        throw new Error("El método mostrarInfo() debe ser implementado por la subclase");
    }
}

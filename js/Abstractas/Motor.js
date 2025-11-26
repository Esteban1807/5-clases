class Motor {
    constructor(velMax) {
        this.velMax = velMax;
    }

    encender() {
        throw new Error("El método encender() debe ser implementado por la subclase");
    }

    apagar() {
        throw new Error("El método apagar() debe ser implementado por la subclase");
    }
}
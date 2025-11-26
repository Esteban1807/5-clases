class MotorCombustion extends Motor {
    constructor(velMax) {
        super(velMax);
    }

    encender() {
        console.log("El motor hace vrooooom");
    }

    apagar() {
        console.log("*silencio*");
    }
}

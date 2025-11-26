function main() {
    const ewe = new MotoElectrica("EWE", "Spark");
    ewe.mostrarInfo();
    console.log("----------------");
    ewe.encenderMotor();
    console.log("----------------");
    ewe.acelerar();
    ewe.frenar();
    ewe.acelerar();
    ewe.frenar();
    ewe.mostrarInfo();
    console.log("----------------");
    ewe.cargarBateria(30);
    ewe.mostrarInfo();
    console.log("----------------");
    console.log("----------------");

    const ferrari = new Carro("Ferrari", "F100", false);
    ferrari.mostrarInfo();
    console.log("----------------");
    ferrari.acelerar();
    ferrari.frenar();
    console.log("----------------");
    ferrari.tanquear(10);
    console.log("----------------");
    console.log("----------------");

    const boeing = new Avion("Avianca", "Boeing", "747");
    boeing.mostrarInfo();
    console.log("----------------");
    boeing.despegar();
    boeing.aterrizar();
    boeing.tanquear(150);
    console.log("----------------");
    console.log("----------------");

    const disney = new Barco("Bavaria", "C50");
    disney.mostrarInfo();
    console.log("----------------");
    disney.zarpar();
    disney.anclar();
    disney.tanquear(50);
    console.log("----------------");
    console.log("----------------");

    const airbus = new Helicoptero("Airbus", "H125");
    airbus.mostrarInfo();
    console.log("----------------");
    airbus.despegar();
    airbus.aterrizar();
    airbus.tanquear(50);
    console.log("----------------");
    console.log("----------------");
}

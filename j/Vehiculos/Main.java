import Clases.*;

public class Main {
    public static void main(String[] args) {
        MotoElectrica ewe= new MotoElectrica("EWE", "Spark");
        ewe.mostrarInfo();
        System.out.println("----------------");
        ewe.encenderMotor();
        System.out.println("----------------");
        ewe.acelerar();
        ewe.frenar();
        ewe.acelerar();
        ewe.frenar();
        ewe.mostrarInfo();
        System.out.println("----------------");
        ewe.cargarBateria(30);
        ewe.mostrarInfo();
        System.out.println("----------------");
        System.out.println("----------------");

        Carro ferrari= new Carro("Ferrari", "F100",false);
        ferrari.mostrarInfo();
        System.out.println("----------------");
        ferrari.acelerar();
        ferrari.frenar();
        System.out.println("----------------");
        ferrari.tanquear(10);
        System.out.println("----------------");
        System.out.println("----------------");

        Avion boeing=new Avion("Avianca", "Boeing", "747");
        boeing.mostrarInfo();
        System.out.println("----------------");
        boeing.despegar();
        boeing.aterrizar();
        boeing.tanquear(150);
        System.out.println("----------------");
        System.out.println("----------------");
 
        Barco disney = new Barco("Bavaria", "C50");
        disney.mostrarInfo();
        System.out.println("----------------");
        disney.zarpar();
        disney.anclar();
        disney.tanquear(50);
        System.out.println("----------------");
        System.out.println("----------------");

        Helicoptero airbus= new Helicoptero("Airbus", "H125");
        airbus.mostrarInfo();
        System.out.println("----------------");
        airbus.despegar();
        airbus.aterrizar();
        airbus.tanquear(50);
        System.out.println("----------------");
        System.out.println("----------------");
        
    }
}

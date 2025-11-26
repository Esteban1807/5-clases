package Clases;
import Abstractas.*;
import Interfaces.*;

public class Avion extends VehiculoAereo implements Combustible{
    private int combustible;
    private MotorCombustion motor;
    private String aerolinea;
    public Avion (String aerolinea, String marca, String modelo){
        super(marca, modelo);
        this.combustible=500;
        this.motor = new MotorCombustion(300);
        this.aerolinea=aerolinea;
    }

    @Override
    public void tanquear(int litros){
        System.out.println("El avion ha echado combustible");
        combustible+=litros;
    }

    @Override
    public void despegar(){
        System.out.println("EL avion despega");
        combustible-=120;
    }
    
    @Override
    public void aterrizar(){
        System.out.println("El avion aterrizo");
    }

    @Override
    public void mostrarInfo(){
        System.out.print("El Avion es "+marca+modelo+" de la aerolinea "+aerolinea);
    }
}

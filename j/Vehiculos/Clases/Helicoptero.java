package Clases;
import Abstractas.*;
import Interfaces.*;

public class Helicoptero extends VehiculoAereo implements Combustible{
    private int combustible;
    private MotorCombustion motor;
    public Helicoptero (String marca, String modelo){
        super(marca, modelo);
        this.combustible=150;
        this.motor = new MotorCombustion(50);
    }

    @Override
    public void tanquear(int litros){
        System.out.println("El helicoptero ha tanqueado");
        combustible+=litros;
    }

    @Override
    public void despegar(){
        System.out.println("*Giran elices*");
        combustible-=3;
    }
    
    @Override
    public void aterrizar(){
        System.out.println("El helicoptero ha aterrizado");
    }

    @Override
    public void mostrarInfo(){
        System.out.print("El helicoptero es "+marca+modelo);
    }
}

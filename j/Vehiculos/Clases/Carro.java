package Clases;
import Abstractas.*;
import Interfaces.*;

public class Carro extends VehiculoTerrestre implements Combustible{
    private int combustible;
    private boolean cuatroPuertas;
    private MotorCombustion motor;
    public Carro (String marca, String modelo, boolean puertas){
        super(marca, modelo);
        this.combustible=15;
        this.cuatroPuertas=puertas;
        this.motor = new MotorCombustion(220);
    }

    @Override
    public void tanquear(int litros){ 
        System.out.println("El carro ha tanqueado");
        combustible+=litros;
    }

    @Override
    public void encenderMotor(){
        motor.encender();
    }

    @Override
    public void acelerar(){
        System.out.println("Guatatatata tsuutututu");
        combustible-=3;
    }
    
    @Override
    public void frenar(){
        System.out.println("El carro ha frenado");
    }

    @Override
    public void mostrarInfo(){
        System.out.print("El carro es "+marca+modelo);
        if (!cuatroPuertas){
            System.out.println(" Y es dos puertas");
        }else {
            System.out.println(" Y es cuatro puertas");
        }
    }
}

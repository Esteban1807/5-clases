package Clases;

import Abstractas.*;
import Interfaces.*;

public class Barco extends VehiculoMaritimo implements Combustible {

    private int combustible;
    private MotorCombustion motor;

    public Barco(String marca, String modelo) {
        super(marca, modelo);
        this.combustible = 200;
        this.motor = new MotorCombustion(50);
    }

    @Override
    public void tanquear(int litros) {
        System.out.println("El Barco ha echado combustible");
        combustible += litros;
    }

    @Override
    public void zarpar() {
        System.out.println("BUUUUUUUUUUUUUUUUU");
        combustible -= 50;
    }

    @Override
    public void anclar() {
        System.out.println("El barco ha sido anclado");
    }

    @Override
    public void mostrarInfo() {
        System.out.println("El barco es " + marca + " " + modelo);
    }
}

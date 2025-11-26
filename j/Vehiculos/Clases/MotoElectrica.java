package Clases;
import Abstractas.*;
import Interfaces.*;

public class MotoElectrica extends VehiculoTerrestre implements Electrico{
    private int bateria;
    private MotorElectrico motor;
    public MotoElectrica(String marca, String modelo){
        super(marca, modelo);
        this.bateria=100;
        this.motor= new MotorElectrico(60);
    }

    @Override
    public void cargarBateria(int porcentaje){
        if (bateria==100){
            System.out.println("La moto ya esta cargada");
        }else if(bateria+porcentaje==100){
            System.out.println("La moto ha cargado "+porcentaje);
            bateria +=porcentaje;
            System.out.println("La carga esta completa");
        } else if (bateria+porcentaje<=100){
            System.out.println("La moto ha cargado "+porcentaje);
            bateria+=porcentaje;
            System.out.println("La moto ha cargado hasta "+bateria);
        }else{
            System.out.println("La moto ha cargado "+(bateria+porcentaje-100)+ " de mas");
            bateria=100;
        }
    }

    @Override
    public void encenderMotor(){
        motor.encender();
    } 

    @Override
    public void acelerar(){
        System.out.println("La moto ha acelerado");
        bateria-=10;
    }

    @Override
    public void frenar(){
        System.out.println("La moto ha frenado");
    }

    @Override
    public void mostrarInfo(){
        System.out.println("La moto electrica "+marca+modelo+" tiene "+bateria+"% de bateria");
    }
}

package Abstractas;
import Interfaces.*;

public abstract class VehiculoTerrestre extends Vehiculo implements Conducible {
    public VehiculoTerrestre(String marca, String modelo){
        super(marca, modelo);
    }

    public abstract void encenderMotor();
}

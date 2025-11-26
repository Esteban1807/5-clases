package Abstractas;
import Interfaces.*;

public abstract class VehiculoAereo extends Vehiculo implements Volable {
    public VehiculoAereo(String marca, String modelo){
        super(marca, modelo);
    }   
}

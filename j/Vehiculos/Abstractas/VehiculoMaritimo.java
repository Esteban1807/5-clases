package Abstractas;
import Interfaces.*;

public abstract class VehiculoMaritimo extends Vehiculo implements Navegable{
   public VehiculoMaritimo(String marca, String modelo){
    super(marca, modelo);
   }
}

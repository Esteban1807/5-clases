package Abstractas;

public class MotorElectrico extends Motor{
    public MotorElectrico (int velMax){
        super(velMax);
    }
    @Override
    public void encender(){
        System.out.println("Esto porque no suena?");
    }
    @Override
    public void apagar(){
        System.out.println("Sigue encendido?");
    }
}

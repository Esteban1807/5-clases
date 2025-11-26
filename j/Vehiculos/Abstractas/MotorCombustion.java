package Abstractas;

public class MotorCombustion extends Motor{
    public MotorCombustion (int velMax){
        super(velMax);
    }
    @Override
    public void encender(){
        System.out.println("El motor hace vrooooom");
    }
    @Override
    public void apagar(){
        System.out.println("*silencio*");
    }
}

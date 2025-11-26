package Abstractas;

public abstract class Motor {
    protected int velMax;
    public Motor(int velMax){
        this.velMax=velMax;
    }
    
    public abstract void encender();
    public abstract void apagar();
}

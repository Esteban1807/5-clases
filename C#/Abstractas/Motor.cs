public abstract class Motor 
{
    protected int velMax;
    public Motor(int velMax)
    {
        velMax=velMax;
    }
    
    public abstract void encender();
    public abstract void apagar();
}

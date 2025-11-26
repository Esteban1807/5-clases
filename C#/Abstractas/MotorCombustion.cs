public class MotorCombustion : Motor
{
    public MotorCombustion (int velMax):base(velMax)
    {
    }
    public override void encender(){
        Console.WriteLine("El motor hace vrooooom");
    }
    public override void apagar(){
        Console.WriteLine("*silencio*");
    }
}

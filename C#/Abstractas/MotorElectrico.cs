public class MotorElectrico : Motor
{
    public MotorElectrico (int velMax) : base(velMax)
    {
    }
    public override void encender()
    {
        Console.WriteLine("Esto porque no suena?");
    }
    public override void apagar()
    {
        Console.WriteLine("Sigue encendido?");
    }
}

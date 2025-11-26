public class MotoElectrica : VehiculoTerrestre, Electrico
{
    private int bateria;
    private MotorElectrico motor;
    public MotoElectrica(string marca, string modelo) : base (marca, modelo)
    {
        bateria=100;
        motor= new MotorElectrico(60);
    }
    public void cargarBateria(int porcentaje)
    {
        if (bateria==100)
        {
            Console.WriteLine("La moto ya esta cargada");
        }else if(bateria+porcentaje==100)
        {
            Console.WriteLine("La moto ha cargado "+porcentaje);
            bateria +=porcentaje;
            Console.WriteLine("La carga esta completa");
        } 
        else if (bateria+porcentaje<=100)
        {
            Console.WriteLine("La moto ha cargado "+porcentaje);
            bateria+=porcentaje;
            Console.WriteLine("La moto ha cargado hasta "+bateria);
        }
        else
        {
            Console.WriteLine("La moto ha cargado "+(bateria+porcentaje-100)+ " de mas");
            bateria=100;
        }
    }

    public override void encenderMotor()
    {
        motor.encender();
    } 

    public override void acelerar(){
        Console.WriteLine("La moto ha acelerado");
        bateria-=10;
    }

    public override void frenar(){
        Console.WriteLine("La moto ha frenado");
    }

    public override void mostrarInfo(){
        Console.WriteLine("La moto electrica "+marca+modelo+" tiene "+bateria+"% de bateria");
    }
}

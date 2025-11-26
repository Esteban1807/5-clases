public class Avion : VehiculoAereo, Combustible{
    private int combustible;
    private MotorCombustion motor;
    private string aerolinea;
    public Avion (string aerolinea, string marca, string modelo):base (marca, modelo)
    {
        combustible=500;
        motor = new MotorCombustion(300);
        aerolinea=aerolinea;
    }

    public void tanquear(int litros){
        Console.WriteLine("El avion ha echado combustible");
        combustible+=litros;
    }

    public override void despegar(){
        Console.WriteLine("EL avion despega");
        combustible-=120;
    }
    
    public override void aterrizar(){
        Console.WriteLine("El avion aterrizo");
    }

    public override void mostrarInfo(){
        Console.WriteLine("El Avion es "+marca+modelo+" de la aerolinea "+aerolinea);
    }
}

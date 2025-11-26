public class Helicoptero : VehiculoAereo, Combustible
{
    private int combustible;
    private MotorCombustion motor;
    public Helicoptero (string marca, string modelo):base(marca, modelo)
    {
        combustible=150;
        motor = new MotorCombustion(50);
    }

    public void tanquear(int litros){
        Console.WriteLine("El helicoptero ha tanqueado");
        combustible+=litros;
    }

    public override void despegar(){
        Console.WriteLine("*Giran elices*");
        combustible-=3;
    }
    
    public override void aterrizar(){
        Console.WriteLine("El helicoptero ha aterrizado");
    }

    public override void mostrarInfo(){
        Console.WriteLine("El helicoptero es "+marca+modelo);
    }
}
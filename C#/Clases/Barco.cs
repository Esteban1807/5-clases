public class Barco : VehiculoMaritimo, Combustible {

    private int combustible;
    private MotorCombustion motor;

    public Barco(string marca, string modelo) : base (marca, modelo)
    {
        combustible = 200;
        motor = new MotorCombustion(50);
    }

    public void tanquear(int litros) {
        Console.WriteLine("El Barco ha echado combustible");
        combustible += litros;
    }

    public override void zarpar() {
        Console.WriteLine("BUUUUUUUUUUUUUUUUU");
        combustible -= 50;
    }

    public override void anclar() {
        Console.WriteLine("El barco ha sido anclado");
    }

    public override void mostrarInfo() {
        Console.WriteLine("El barco es " + marca + " " + modelo);
    }
}

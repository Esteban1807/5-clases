public class Program
{
    public static void Main(string[] args)
    {
        MotoElectrica ewe = new MotoElectrica("EWE", "Spark");
        ewe.mostrarInfo();
        Console.WriteLine("----------------");
        ewe.encenderMotor();
        Console.WriteLine("----------------");
        ewe.acelerar();
        ewe.frenar();
        ewe.acelerar();
        ewe.frenar();
        ewe.mostrarInfo();
        Console.WriteLine("----------------");
        ewe.cargarBateria(30);
        ewe.mostrarInfo();
        Console.WriteLine("----------------");
        Console.WriteLine("----------------");

        Carro ferrari = new Carro("Ferrari", "F100", false);
        ferrari.mostrarInfo();
        Console.WriteLine("----------------");
        ferrari.acelerar();
        ferrari.frenar();
        Console.WriteLine("----------------");
        ferrari.tanquear(10);
        Console.WriteLine("----------------");
        Console.WriteLine("----------------");

        Avion boeing = new Avion("Avianca", "Boeing", "747");
        boeing.mostrarInfo();
        Console.WriteLine("----------------");
        boeing.despegar();
        boeing.aterrizar();
        boeing.tanquear(150);
        Console.WriteLine("----------------");
        Console.WriteLine("----------------");

        Barco disney = new Barco("Bavaria", "C50");
        disney.mostrarInfo();
        Console.WriteLine("----------------");
        disney.zarpar();
        disney.anclar();
        disney.tanquear(50);
        Console.WriteLine("----------------");
        Console.WriteLine("----------------");

        Helicoptero airbus = new Helicoptero("Airbus", "H125");
        airbus.mostrarInfo();
        Console.WriteLine("----------------");
        airbus.despegar();
        airbus.aterrizar();
        airbus.tanquear(50);
        Console.WriteLine("----------------");
        Console.WriteLine("----------------");
    }
}
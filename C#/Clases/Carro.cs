public class Carro : VehiculoTerrestre, Combustible{
    private int combustible;
    private bool cuatroPuertas;
    private MotorCombustion motor;
    public Carro (string marca, string modelo, bool puertas) : base (marca, modelo)
    {
        combustible=15;
        cuatroPuertas=puertas;
        motor = new MotorCombustion(220);
    }

    public void tanquear(int litros){ 
        Console.WriteLine("El carro ha tanqueado");
        combustible+=litros;
    }

    public override void encenderMotor(){
        motor.encender();
    }

    public override void acelerar(){
        Console.WriteLine("Guatatatata tsuutututu");
        combustible-=3;
    }
    
    public override void frenar(){
        Console.WriteLine("El carro ha frenado");
    }

    public override void mostrarInfo(){
        Console.WriteLine("El carro es "+marca+modelo);
        if (!cuatroPuertas){
            Console.WriteLine(" Y es dos puertas");
        }else {
            Console.WriteLine(" Y es cuatro puertas");
        }
    }
}

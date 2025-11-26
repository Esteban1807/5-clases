public abstract class VehiculoTerrestre : Vehiculo, Conducible
{
    public VehiculoTerrestre(string marca, string modelo)
        : base(marca, modelo)
    {
    }
    public abstract void encenderMotor();
    public abstract void acelerar();
    public abstract void frenar();
}

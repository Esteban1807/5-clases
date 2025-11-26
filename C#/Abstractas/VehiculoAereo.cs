public abstract class VehiculoAereo : Vehiculo, Volable
{
    public VehiculoAereo(string marca, string modelo)
        : base(marca, modelo)
    {
    }
    public abstract void despegar();
    public abstract void aterrizar();
}

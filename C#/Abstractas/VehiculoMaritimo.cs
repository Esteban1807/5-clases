public abstract class VehiculoMaritimo : Vehiculo, Navegable
{
    public VehiculoMaritimo(string marca, string modelo)
        : base(marca, modelo)
    {
    }
    public abstract void zarpar();
    public abstract void anclar();
}

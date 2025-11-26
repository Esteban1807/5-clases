public abstract class Vehiculo{
    protected string marca;
    protected string modelo;
    public Vehiculo(string marca, string modelo)
    {
        marca=marca;
        modelo=modelo;
    }
    public abstract void mostrarInfo();
}

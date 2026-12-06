package inventario

import (
	"errors"
	"fmt"
	"strings"
)

type Vendible interface {
	Codigo() string
	Nombre() string
	Precio() float64
	Stock() int
	DescontarStock(cantidad int) error
	Detalle() string
}

type Prenda struct {
	codigo string
	nombre string
	talla  string
	precio float64
	stock  int
}

func NewPrenda(codigo, nombre, talla string, precio float64, stock int) (*Prenda, error) {
	if strings.TrimSpace(codigo) == "" || strings.TrimSpace(nombre) == "" || strings.TrimSpace(talla) == "" {
		return nil, errors.New("código, nombre y talla son obligatorios")
	}
	if precio <= 0 || stock < 0 {
		return nil, errors.New("el precio debe ser mayor a 0 y el stock no puede ser negativo")
	}
	return &Prenda{
		codigo: strings.ToUpper(strings.TrimSpace(codigo)),
		nombre: strings.TrimSpace(nombre),
		talla:  strings.ToUpper(strings.TrimSpace(talla)),
		precio: precio,
		stock:  stock,
	}, nil
}

func (p Prenda) Codigo() string  { return p.codigo }
func (p Prenda) Nombre() string  { return p.nombre }
func (p Prenda) Talla() string   { return p.talla }
func (p Prenda) Precio() float64 { return p.precio }
func (p Prenda) Stock() int      { return p.stock }

func (p *Prenda) SetPrecio(nuevoPrecio float64) error {
	if nuevoPrecio <= 0 {
		return fmt.Errorf("precio inválido (%.2f): debe ser mayor a 0", nuevoPrecio)
	}
	p.precio = nuevoPrecio
	return nil
}

func (p *Prenda) DescontarStock(cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad a descontar debe ser mayor a 0")
	}
	if cantidad > p.stock {
		return fmt.Errorf("stock insuficiente para %s (disponible: %d, solicitado: %d)", p.nombre, p.stock, cantidad)
	}
	p.stock -= cantidad
	return nil
}

func (p *Prenda) ReponerStock(cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad a reponer debe ser mayor a 0")
	}
	p.stock += cantidad
	return nil
}

func (p Prenda) Detalle() string {
	return fmt.Sprintf("[Prenda] %s - %s (Talla %s) | $%.2f | Stock: %d",
		p.codigo, p.nombre, p.talla, p.precio, p.stock)
}

type Accesorio struct {
	codigo   string
	nombre   string
	material string
	precio   float64
	stock    int
}

func NewAccesorio(codigo, nombre, material string, precio float64, stock int) (*Accesorio, error) {
	if strings.TrimSpace(codigo) == "" || strings.TrimSpace(nombre) == "" || strings.TrimSpace(material) == "" {
		return nil, errors.New("código, nombre y material son obligatorios")
	}
	if precio <= 0 || stock < 0 {
		return nil, errors.New("el precio debe ser mayor a 0 y el stock no puede ser negativo")
	}
	return &Accesorio{
		codigo:   strings.ToUpper(strings.TrimSpace(codigo)),
		nombre:   strings.TrimSpace(nombre),
		material: strings.TrimSpace(material),
		precio:   precio,
		stock:    stock,
	}, nil
}

func (a Accesorio) Codigo() string   { return a.codigo }
func (a Accesorio) Nombre() string   { return a.nombre }
func (a Accesorio) Material() string { return a.material }
func (a Accesorio) Precio() float64  { return a.precio }
func (a Accesorio) Stock() int       { return a.stock }

func (a *Accesorio) SetPrecio(nuevoPrecio float64) error {
	if nuevoPrecio <= 0 {
		return fmt.Errorf("precio inválido (%.2f): debe ser mayor a 0", nuevoPrecio)
	}
	a.precio = nuevoPrecio
	return nil
}

func (a *Accesorio) DescontarStock(cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad a descontar debe ser mayor a 0")
	}
	if cantidad > a.stock {
		return fmt.Errorf("stock insuficiente para %s (disponible: %d, solicitado: %d)", a.nombre, a.stock, cantidad)
	}
	a.stock -= cantidad
	return nil
}

func (a Accesorio) Detalle() string {
	return fmt.Sprintf("[Accesorio] %s - %s (%s) | $%.2f | Stock: %d",
		a.codigo, a.nombre, a.material, a.precio, a.stock)
}

type Inventario struct {
	productos map[string]Vendible
}

func NewInventario() *Inventario {
	return &Inventario{productos: make(map[string]Vendible)}
}

func (inv *Inventario) RegistrarProducto(p Vendible) error {
	if p == nil {
		return errors.New("el producto no puede ser nulo")
	}
	if _, existe := inv.productos[p.Codigo()]; existe {
		return fmt.Errorf("el código %s ya está registrado", p.Codigo())
	}
	inv.productos[p.Codigo()] = p
	return nil
}

func (inv *Inventario) BuscarPorCodigo(codigo string) (Vendible, error) {
	prod, existe := inv.productos[strings.ToUpper(strings.TrimSpace(codigo))]
	if !existe {
		return nil, fmt.Errorf("producto %q no encontrado", codigo)
	}
	return prod, nil
}

func (inv *Inventario) ListarProductos() []Vendible {
	lista := make([]Vendible, 0, len(inv.productos))
	for _, p := range inv.productos {
		lista = append(lista, p)
	}
	return lista
}

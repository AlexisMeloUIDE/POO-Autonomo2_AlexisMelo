package venta

import (
	"errors"
	"fmt"
	"strings"

	"tienda-ropa/inventario"
)

type ItemVenta struct {
	producto  inventario.Vendible
	cantidad  int
	descuento float64
}

// NewItemVenta crea y valida una línea de venta.
func NewItemVenta(producto inventario.Vendible, cantidad int, descuento float64) (*ItemVenta, error) {
	if producto == nil {
		return nil, errors.New("el producto no puede ser nulo")
	}
	if cantidad <= 0 {
		return nil, errors.New("la cantidad debe ser mayor a 0")
	}
	if descuento < 0 || descuento > 100 {
		return nil, errors.New("el descuento debe estar entre 0% y 100%")
	}
	return &ItemVenta{producto: producto, cantidad: cantidad, descuento: descuento}, nil
}

func (iv ItemVenta) Producto() inventario.Vendible { return iv.producto }
func (iv ItemVenta) Cantidad() int                 { return iv.cantidad }
func (iv ItemVenta) Descuento() float64            { return iv.descuento }

// Subtotal calcula el valor de la línea aplicando su porcentaje de descuento.
func (iv ItemVenta) Subtotal() float64 {
	bruto := iv.producto.Precio() * float64(iv.cantidad)
	return bruto - (bruto * iv.descuento / 100.0)
}

type Venta struct {
	id         string
	cliente    string
	items      []ItemVenta
	confirmada bool
}

// NewVenta inicia una orden de compra abierta para un cliente.
func NewVenta(id, cliente string) (*Venta, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(cliente) == "" {
		return nil, errors.New("el ID de venta y el cliente son obligatorios")
	}
	return &Venta{
		id:      strings.ToUpper(strings.TrimSpace(id)),
		cliente: strings.TrimSpace(cliente),
		items:   make([]ItemVenta, 0),
	}, nil
}

func (v Venta) ID() string         { return v.id }
func (v Venta) Cliente() string    { return v.cliente }
func (v Venta) Confirmada() bool   { return v.confirmada }
func (v Venta) Items() []ItemVenta { return append([]ItemVenta(nil), v.items...) }

// AgregarItem añade una línea verificando que haya stock suficiente.
func (v *Venta) AgregarItem(item ItemVenta) error {
	if v.confirmada {
		return errors.New("la venta ya fue confirmada")
	}
	acumulado := item.Cantidad()
	for _, actual := range v.items {
		if actual.Producto().Codigo() == item.Producto().Codigo() {
			acumulado += actual.Cantidad()
		}
	}
	if acumulado > item.Producto().Stock() {
		return fmt.Errorf("stock insuficiente para %s (disponible: %d, solicitado: %d)",
			item.Producto().Nombre(), item.Producto().Stock(), acumulado)
	}
	v.items = append(v.items, item)
	return nil
}

// SubtotalNeto suma los subtotales de todas las líneas antes de impuestos.
func (v Venta) SubtotalNeto() float64 {
	var total float64
	for _, item := range v.items {
		total += item.Subtotal()
	}
	return total
}

// Confirmar cierra la venta y descuenta el stock real de cada producto.
func (v *Venta) Confirmar() error {
	if v.confirmada {
		return errors.New("la venta ya fue confirmada anteriormente")
	}
	if len(v.items) == 0 {
		return errors.New("no se puede confirmar una venta vacía")
	}
	for _, item := range v.items {
		if err := item.Producto().DescontarStock(item.Cantidad()); err != nil {
			return err
		}
	}
	v.confirmada = true
	return nil
}

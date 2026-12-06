package facturacion

import (
	"errors"
	"fmt"
	"strings"

	"tienda-ropa/venta"
)

const TasaIVA = 0.15

type Factura struct {
	numero   string
	cliente  string
	items    []venta.ItemVenta
	subtotal float64
	iva      float64
	total    float64
}

// NewFactura crea una factura válida únicamente si la venta ya fue confirmada.
func NewFactura(numero string, v *venta.Venta) (*Factura, error) {
	if strings.TrimSpace(numero) == "" || v == nil {
		return nil, errors.New("número de factura y venta son obligatorios")
	}
	if !v.Confirmada() {
		return nil, errors.New("la venta debe estar confirmada antes de facturar")
	}
	sub := v.SubtotalNeto()
	iva := sub * TasaIVA
	return &Factura{
		numero:   strings.ToUpper(strings.TrimSpace(numero)),
		cliente:  v.Cliente(),
		items:    v.Items(),
		subtotal: sub,
		iva:      iva,
		total:    sub + iva,
	}, nil
}

// Getters con receptor de valor.
func (f Factura) Numero() string    { return f.numero }
func (f Factura) Cliente() string   { return f.cliente }
func (f Factura) Subtotal() float64 { return f.subtotal }
func (f Factura) IVA() float64      { return f.iva }
func (f Factura) Total() float64    { return f.total }

// GenerarDetalle formatea el recibo listo para imprimir en consola.
func (f Factura) GenerarDetalle() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "--- FACTURA %s | Cliente: %s ---\n", f.numero, f.cliente)
	for _, it := range f.items {
		fmt.Fprintf(&sb, "  %s x%d (Desc: %.0f%%) -> $%.2f\n",
			it.Producto().Nombre(), it.Cantidad(), it.Descuento(), it.Subtotal())
	}
	fmt.Fprintf(&sb, "Subtotal: $%.2f | IVA (15%%): $%.2f | TOTAL: $%.2f",
		f.subtotal, f.iva, f.total)
	return sb.String()
}

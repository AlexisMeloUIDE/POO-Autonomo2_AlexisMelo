package reportes

import (
	"errors"
	"fmt"
	"strings"

	"tienda-ropa/facturacion"
	"tienda-ropa/inventario"
)

// ReporteGeneral guarda las facturas en un slice cronológico y controla el stock mínimo.
type ReporteGeneral struct {
	stockMinimo int
	facturas    []*facturacion.Factura
}

func NewReporteGeneral(stockMinimo int) (*ReporteGeneral, error) {
	if stockMinimo < 0 {
		return nil, errors.New("el stock mínimo no puede ser negativo")
	}
	return &ReporteGeneral{
		stockMinimo: stockMinimo,
		facturas:    make([]*facturacion.Factura, 0),
	}, nil
}

func (r *ReporteGeneral) RegistrarFactura(f *facturacion.Factura) error {
	if f == nil {
		return errors.New("no se puede registrar una factura nula")
	}
	r.facturas = append(r.facturas, f)
	return nil
}

// ResumenVentas devuelve el total de comprobantes e ingresos acumulados.
func (r ReporteGeneral) ResumenVentas() string {
	var totalRecaudado float64
	for _, f := range r.facturas {
		totalRecaudado += f.Total()
	}
	return fmt.Sprintf("=== REPORTE DE VENTAS ===\nFacturas emitidas: %d | Recaudación total (con IVA): $%.2f",
		len(r.facturas), totalRecaudado)
}

func (r ReporteGeneral) AlertaInventario(inv *inventario.Inventario) string {
	if inv == nil {
		return "=== ESTADO DE INVENTARIO ===\nInventario no disponible."
	}

	var sb strings.Builder
	sb.WriteString("=== ESTADO DE INVENTARIO ===\n")
	for _, p := range inv.ListarProductos() {
		estado := "OK"
		if p.Stock() == 0 {
			estado = "AGOTADO"
		} else if p.Stock() <= r.stockMinimo {
			estado = "STOCK BAJO (REORDENAR)"
		}
		fmt.Fprintf(&sb, "  %s - %s: %d uds -> %s\n", p.Codigo(), p.Nombre(), p.Stock(), estado)
	}
	return strings.TrimSpace(sb.String())
}

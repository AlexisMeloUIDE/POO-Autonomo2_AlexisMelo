package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"tienda-ropa/facturacion"
	"tienda-ropa/inventario"
	"tienda-ropa/reportes"
	"tienda-ropa/venta"
)

func leerTexto(sc *bufio.Scanner, mensaje string) string {
	fmt.Print(mensaje)
	sc.Scan()
	return strings.TrimSpace(sc.Text())
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	inv := inventario.NewInventario()
	rep, _ := reportes.NewReporteGeneral(3)

	// Precargar catálogo inicial para pruebas rápidas
	p1, _ := inventario.NewPrenda("PRD-01", "Camiseta Oversize", "M", 22.00, 10)
	p2, _ := inventario.NewPrenda("PRD-02", "Jean Cargo", "32", 45.00, 4)
	a1, _ := inventario.NewAccesorio("ACC-01", "Gorra Urbana", "Algodón", 15.00, 6)
	_ = inv.RegistrarProducto(p1)
	_ = inv.RegistrarProducto(p2)
	_ = inv.RegistrarProducto(a1)

	numVenta := 1

	for {
		fmt.Println("\n==========================================")
		fmt.Println("   TIENDA DE ROPA - MENÚ PRINCIPAL")
		fmt.Println("==========================================")
		fmt.Println("1. Ver catálogo de productos")
		fmt.Println("2. Registrar nueva prenda o accesorio")
		fmt.Println("3. Registrar una venta y emitir factura")
		fmt.Println("4. Ver reporte de ventas y alertas de stock")
		fmt.Println("0. Salir")

		opcion := leerTexto(sc, "Seleccione una opción: ")

		switch opcion {
		case "1":
			fmt.Println("\n>> CATÁLOGO DISPONIBLE:")
			for _, prod := range inv.ListarProductos() {
				fmt.Println(" ", prod.Detalle())
			}

		case "2":
			tipo := leerTexto(sc, "Tipo (1 = Prenda, 2 = Accesorio): ")
			codigo := leerTexto(sc, "Código SKU (ej. PRD-03): ")
			nombre := leerTexto(sc, "Nombre: ")
			precioStr := leerTexto(sc, "Precio ($): ")
			stockStr := leerTexto(sc, "Stock inicial: ")

			precio, errP := strconv.ParseFloat(precioStr, 64)
			stock, errS := strconv.Atoi(stockStr)
			if errP != nil || errS != nil {
				fmt.Println("[Error] Precio o stock deben ser valores numéricos.")
				continue
			}

			var nuevoProd inventario.Vendible
			var err error
			if tipo == "1" {
				talla := leerTexto(sc, "Talla (S, M, L, 32...): ")
				nuevoProd, err = inventario.NewPrenda(codigo, nombre, talla, precio, stock)
			} else if tipo == "2" {
				material := leerTexto(sc, "Material (Cuero, Algodón...): ")
				nuevoProd, err = inventario.NewAccesorio(codigo, nombre, material, precio, stock)
			} else {
				fmt.Println("[Error] Tipo no válido.")
				continue
			}

			if err != nil {
				fmt.Println("[Error de validación]", err)
				continue
			}
			if err := inv.RegistrarProducto(nuevoProd); err != nil {
				fmt.Println("[Error en inventario]", err)
				continue
			}
			fmt.Println("[OK] Producto registrado:", nuevoProd.Detalle())

		case "3":
			cliente := leerTexto(sc, "Nombre del cliente: ")
			idVenta := fmt.Sprintf("V-%03d", numVenta)
			orden, err := venta.NewVenta(idVenta, cliente)
			if err != nil {
				fmt.Println("[Error]", err)
				continue
			}

			for {
				cod := leerTexto(sc, "Código de producto a agregar (o 'fin' para cobrar): ")
				if strings.EqualFold(cod, "fin") {
					break
				}

				prod, err := inv.BuscarPorCodigo(cod)
				if err != nil {
					fmt.Println("[Error]", err)
					continue
				}

				cantStr := leerTexto(sc, fmt.Sprintf("Cantidad de %s (Stock %d): ", prod.Nombre(), prod.Stock()))
				descStr := leerTexto(sc, "Descuento % (0 si no aplica): ")

				cant, errC := strconv.Atoi(cantStr)
				desc, errD := strconv.ParseFloat(descStr, 64)
				if errC != nil || errD != nil {
					fmt.Println("[Error] Cantidad y descuento deben ser números.")
					continue
				}

				item, err := venta.NewItemVenta(prod, cant, desc)
				if err != nil {
					fmt.Println("[Error]", err)
					continue
				}
				if err := orden.AgregarItem(*item); err != nil {
					fmt.Println("[Error]", err)
					continue
				}
				fmt.Println("[OK] Artículo agregado a la orden.")
			}

			if err := orden.Confirmar(); err != nil {
				fmt.Println("[Venta cancelada]", err)
				continue
			}

			idFactura := fmt.Sprintf("FAC-%03d", numVenta)
			fac, err := facturacion.NewFactura(idFactura, orden)
			if err != nil {
				fmt.Println("[Error facturando]", err)
				continue
			}
			_ = rep.RegistrarFactura(fac)
			numVenta++

			fmt.Println("\n" + fac.GenerarDetalle())

		case "4":
			fmt.Println("\n" + rep.ResumenVentas())
			fmt.Println("\n" + rep.AlertaInventario(inv))

		case "0":
			fmt.Println("Saliendo del sistema...")
			return

		default:
			fmt.Println("[Error] Opción no reconocida.")
		}
	}
}

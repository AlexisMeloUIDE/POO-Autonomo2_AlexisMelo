# Sistema de Gestión para Tienda de Ropa (`tienda-ropa`)

**Asignatura:** Programación Orientada a Objetos (Go) — Universidad Internacional del Ecuador (UIDE)  
**Actividad:** Aprendizaje Autónomo 2 · Desarrollo del Sistema de Gestión  
**Autor:** Alexis Melo (`@AlexisMeloUIDE`)  
**Repositorio:** `POO-Autonomo2_AlexisMelo/tienda-ropa`

---

## 1. Descripción General y Evolución (AA1 → AA2)

Este proyecto implementa el sistema de gestión comercial para una tienda de indumentaria, evolucionando la arquitectura modular del **Aprendizaje Autónomo 1** hacia un diseño orientado a objetos idiomático en **Go**:

* **Etapa 1 (AA1):** Cuatro paquetes de dominio (`inventario`, `venta`, `facturacion`, `reportes`) compuestos por 12 funciones independientes que operaban sobre variables primitivas.
* **Etapa 2 (AA2):** Refactorización de las funciones sueltas en **entidades (`structs`) con constructores (`NewX`) y métodos**, aplicando **encapsulación**, **manejo explícito de errores (`error`)**, selección justificada de **estructuras de datos (`map` y `slice`)**, **polimorfismo** mediante la interfaz `Vendible` e interacción por consola mediante menú CLI en `main.go`.

---

## 2. Estructura del Repositorio

```text
tienda-ropa/
├── go.mod                      # Declaración del módulo raíz (module tienda-ropa)
├── main.go                     # Punto de entrada y menú interactivo por consola (CLI)
├── README.md                   # Documentación técnica y decisiones de diseño
├── inventario/
│   └── inventario.go           # Interfaz Vendible, structs Prenda, Accesorio e Inventario
├── venta/
│   └── venta.go                # Structs ItemVenta y Venta (carrito y confirmación)
├── facturacion/
│   └── facturacion.go          # Struct Factura y cálculo de IVA (15% vigente en Ecuador)
└── reportes/
    └── reportes.go             # Struct ReporteGeneral, recaudación y alertas de stock
```

---

## 3. Entidades Modeladas (`structs` y Constructores `NewX`)

En Go no existen clases; el modelado orientado a objetos se implementa mediante `structs` con estado encapsulado y métodos asociados, instanciados mediante constructores `NewX` que validan los datos desde su creación:

| Paquete | Entidad (`struct`) | Constructor | Responsabilidad Principal |
| :--- | :--- | :--- | :--- |
| `inventario` | `Prenda` | `NewPrenda(codigo, nombre, talla, precio, stock)` | Modela prendas de vestir con talla; controla su precio y existencias. |
| `inventario` | `Accesorio` | `NewAccesorio(codigo, nombre, material, precio, stock)` | Modela complementos (gorras, cinturones) con material de fabricación. |
| `inventario` | `Inventario` | `NewInventario()` | Administra el catálogo activo de artículos `Vendible` indexados por código SKU. |
| `venta` | `ItemVenta` | `NewItemVenta(producto, cantidad, descuento)` | Representa una línea de compra con cantidad, porcentaje de descuento y cálculo de subtotal. |
| `venta` | `Venta` | `NewVenta(id, cliente)` | Agrupa los ítems seleccionados por un cliente, evita sobreventa y descuenta stock al confirmar. |
| `facturacion` | `Factura` | `NewFactura(numero, venta)` | Emite un comprobante sobre una venta confirmada aplicando el IVA del 15%. |
| `reportes` | `ReporteGeneral` | `NewReporteGeneral(stockMinimo)` | Consolida las facturas emitidas y alerta sobre productos bajo el umbral mínimo de stock. |

---

## 4. Decisiones de Diseño

### 4.1. Por qué estas entidades
Se dividió el dominio en entidades cohesivas con una única responsabilidad: separar `Prenda` y `Accesorio` permite representar atributos propios de cada categoría (`talla` frente a `material`) sin mezclar campos opcionales en una sola estructura; separar `ItemVenta` de `Venta` permite calcular descuentos por línea individual antes de consolidar la orden; y mantener `Factura` independiente de `Venta` asegura que solo las órdenes confirmadas generen comprobantes con impuestos.

### 4.2. Receptores de Puntero (`*T`) vs. Receptores de Valor (`T`)
La elección de receptores responde a la **mutabilidad del estado** y la **eficiencia en memoria**:

* **Receptores de Puntero (`*Prenda`, `*Accesorio`, `*Inventario`, `*Venta`, `*ReporteGeneral`):**
  Se usan en métodos que modifican el estado interno de la instancia original o añaden elementos a sus colecciones, evitando trabajar sobre copias temporales:
  * `SetPrecio(nuevoPrecio)`, `DescontarStock(cantidad)` y `ReponerStock(cantidad)`: alteran directamente el precio y el inventario del artículo en memoria.
  * `RegistrarProducto(p)`, `AgregarItem(item)`, `Confirmar()` y `RegistrarFactura(f)`: modifican las colecciones internas (`map` o `slice`) y el estado `confirmada` de la orden.
* **Receptores de Valor (`Prenda`, `Accesorio`, `ItemVenta`, `Venta`, `Factura`, `ReporteGeneral`):**
  Se usan en métodos de solo lectura (getters, cálculos y formateo de reportes) donde no se modifica la instancia:
  * `Codigo()`, `Nombre()`, `Precio()`, `Stock()`, `Subtotal()`, `SubtotalNeto()`, `Total()`, `GenerarDetalle()`, `ResumenVentas()` y `AlertaInventario()`.

### 4.3. Elección de Estructuras de Datos: `map` vs. `slice`
Cada colección responde al patrón de consulta requerido por el negocio:

* **`map[string]Vendible` en `Inventario`:**
  * **Por qué `map`:** En el punto de venta la operación principal es buscar un artículo a partir de su código SKU (`"PRD-01"`, `"ACC-01"`) y bloquear códigos duplicados. El `map` permite búsqueda e inserción directa por clave en complejidad promedio $O(1)$.
* **`[]ItemVenta` en `Venta` y `[]*facturacion.Factura` en `ReporteGeneral`:**
  * **Por qué `slice`:** Tanto en el carrito de compra como en el registro de facturas emitidas importa conservar el **orden cronológico** en que se añaden los artículos o se generan los comprobantes, además de permitir su recorrido secuencial para sumar subtotales e ingresos.

### 4.4. Encapsulación al Estilo Go
Todos los campos de los `structs` comienzan con letra minúscula (no exportados fuera de su paquete), impidiendo que `main.go` altere precios negativos o saldos de inventario sin validación:

* **Getters idiomáticos:** Siguen la convención de Go sin el prefijo `Get` (`Precio()`, `Stock()`, `Cliente()`, `Total()`).
* **Copia defensiva:** El método `Venta.Items()` retorna una copia nueva del slice (`append([]ItemVenta(nil), v.items...)`) para evitar que código externo altere las líneas de una venta desde fuera del paquete.
* **Setters validados:** Métodos como `SetPrecio()` utilizan receptor puntero y validan que el nuevo valor sea estrictamente mayor a cero antes de asignarlo.

### 4.5. Manejo Explícito de Errores (`error`)
Todas las operaciones que pueden fallar retornan `error` como último valor y son verificadas explícitamente por quien las invoca:

* **Constructores `NewX`:** Rechazan cadenas vacías, precios menores o iguales a cero, stocks negativos, descuentos fuera del rango `0%–100%` o intentos de facturar una venta no confirmada.
* **Control de inventario en `Venta`:** `AgregarItem` suma las unidades acumuladas del mismo código SKU dentro del carrito para impedir sobreventa antes de llegar a `Confirmar()`.
* **Resiliencia en `main.go`:** Los errores de entrada de usuario o reglas de negocio se capturan y muestran en pantalla sin detener la ejecución del menú.

### 4.6. Interfaz `Vendible` y Polimorfismo
La interfaz `inventario.Vendible` desacopla la gestión de catálogo, ventas y reportes del tipo concreto de producto:

```go
type Vendible interface {
	Codigo() string
	Nombre() string
	Precio() float64
	Stock() int
	DescontarStock(cantidad int) error
	Detalle() string
}
```

* **Implementaciones:** Tanto `Prenda` como `Accesorio` implementan implícitamente todos los métodos de `Vendible`.
* **Uso polimórfico:** `Inventario` almacena ambas estructuras en un mismo `map[string]Vendible`; `ItemVenta` acepta cualquier `Vendible` en una misma orden de compra; y `ReporteGeneral.AlertaInventario()` evalúa el stock de prendas y accesorios de forma uniforme.

---

## 5. Ejecución y Uso del Sistema

### Requisitos
* **Go 1.22** o superior.

### Comandos de Ejecución
Dentro de la carpeta `tienda-ropa`:

```bash
go vet ./...
go run .
```

### Funcionalidades del Menú Interactivo (`main.go`)
Al iniciar el programa se precargan 3 artículos de ejemplo (`PRD-01`, `PRD-02`, `ACC-01`) y se despliega el menú principal por consola:
1. **Ver catálogo de productos:** Lista polimórficamente prendas y accesorios con su precio y stock actual.
2. **Registrar nueva prenda o accesorio:** Permite crear instancias de `Prenda` o `Accesorio` validando duplicados y valores numéricos.
3. **Registrar una venta y emitir factura:** Permite buscar productos por código SKU, aplicar descuentos por línea, validar disponibilidad en tiempo real, confirmar la orden descontando existencias y emitir la factura con IVA del 15%.
4. **Ver reporte de ventas y alertas de stock:** Muestra el total recaudado de las facturas emitidas y alerta sobre productos cuyo stock cayó a `<= 3` unidades.

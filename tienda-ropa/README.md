# Sistema de Gestión para Tienda de Ropa 

Sistema modular de gestión comercial desarrollado en **Go (Golang)** como parte del **Aprendizaje Autónomo 1** de la asignatura *Programación Orientada a Objetos*. 

El proyecto automatiza las funciones funamentales de unatienda de ropa mediante el uso de 4 paquetes funcionales dentro de un único módulo de Go.

## Tabla de funciones resumida

El proyecto sigue una estructura de módulo único (`go.mod`) dividido en 4 paquetes con responsabilidades delimitadas:

| Paquete | Responsabilidad Principal | Funciones Clave |
| :--- | :--- | :--- |
| **`venta`** | Definición de prenda, factura y gestión del carrito de compras. | `CrearPrenda`, `NuevoCarrito`, `AgregarItem` |
| **`inventario`** | Filtros, búsqueda por ID y control de existencias. | `FiltrarPorCategoria`, `BuscarPorID`, `ActualizarStock` |
| **`facturacion`** | Sección financiera para cálculo de subtotales, descuentos e impestos. | `CalcularSubtotal`, `AplicarDescuento`, `CalcularIVA`, `GenerarFactura` |
| **`reportes`** | Análisis de las ventas totales e identificación de stock crítico. | `TotalVentas`, `ObtenerStockBajo` |

---

## Estructura del Repositorio

```text
tienda-ropa/
├── go.mod                  ← Módulo raíz de Go (go mod init tienda-ropa)
├── README.md               ← Documentación general del proyecto
├── main.go                 ← Paquete principal
├── venta/                  ← Paquete 1: Definición de prenda, carrito, factura
│   └── venta.go
├── inventario/             ← Paquete 2: Filtros, búsquedas y control de stock
│   └── inventario.go
├── facturacion/            ← Paquete 3: Operaciones matemáticas para las facturas
│   └── facturacion.go
└── reportes/               ← Paquete 4: Analísis de ventas y alertas de stock
    └── reportes.go
```
# Sistema de Gestión para Tienda de Ropa (`tienda-ropa`)

**Asignatura:** Programación Orientada a Objetos (Go) — Universidad Internacional del Ecuador (UIDE)  
**Actividad:** Aprendizaje Autónomo 2 · Desarrollo del Sistema de Gestión  
**Autor:** Alexis Melo (`@AlexisMeloUIDE`)  
**Repositorio:** `POO-Autonomo2_AlexisMelo/tienda-ropa`

---

## 1. Descripción General y Evolución Arquitectónica

Este proyecto implementa el sistema de gestión comercial para una tienda de indumentaria (**Urban Style Quito**), evolucionando la arquitectura modular definida en el Aprendizaje Autónomo 1 hacia un diseño orientado a objetos idiomático en **Go**.

* **Etapa 1 (AA1):** Separación del dominio en cuatro paquetes (`inventario`, `venta`, `facturacion`, `reportes`) compuestos por funciones independientes que operaban sobre tipos primitivos.
* **Etapa 2 (AA2):** Transformación de las funciones sueltas en **entidades (`structs`) con constructores (`NewX`) y métodos**, incorporación de **encapsulación**, **manejo explícito de errores (`error`)**, selección justificada de **estructuras de datos (`map` y `slice`)** y **polimorfismo** mediante la interfaz `Vendible`.

---

## 2. Estructura del Repositorio

El sistema conserva un único módulo raíz (`module tienda-ropa`) orquestado desde `main.go`:

```text
tienda-ropa/
├── go.mod                      # Definición del módulo raíz de Go
├── main.go                     # Punto de entrada, orquestación y pruebas de validación
├── README.md                   # Documentación técnica y decisiones de diseño
├── inventario/
│   └── inventario.go           # Interfaz Vendible, structs Prenda, Accesorio e Inventario
├── venta/
│   └── venta.go                # Structs ItemVenta y Venta (carrito y confirmación de orden)
├── facturacion/
│   └── facturacion.go          # Struct Factura y cálculo de IVA (15% vigente en Ecuador)
└── reportes/
    └── reportes.go             # Struct ReporteGeneral, consolidación financiera y alertas
```

---

## 3. Modelado de Entidades (`structs` y Constructores)

En Go no existen clases; el modelado orientado a objetos se resuelve mediante `structs` que agrupan estado y métodos asociados, instanciados a través de funciones constructoras `NewX` que garantizan estados válidos desde su creación:

| Paquete | Entidad (`struct`) | Constructor | Responsabilidad Principal |
| :--- | :--- | :--- | :--- |
| `inventario` | `Prenda` | `NewPrenda(...)` | Modela piezas de vestir con atributos de talla y categoría; controla su precio y existencias. |
| `inventario` | `Accesorio` | `NewAccesorio(...)` | Modela complementos (gorras, cinturones) con material y modalidad de talla única/ajustable. |
| `inventario` | `Inventario` | `NewInventario()` | Administra el catálogo activo de artículos `Vendible` indexados por código SKU. |
| `venta` | `ItemVenta` | `NewItemVenta(...)` | Representa una línea del carrito con cantidad, porcentaje de descuento y cálculos de subtotal. |
| `venta` | `Venta` | `NewVenta(...)` | Agrupa los ítems de un cliente, valida disponibilidad acumulada y confirma la orden. |
| `facturacion` | `Factura` | `NewFactura(...)` | Genera un comprobante inmutable a partir de una venta confirmada aplicando el 15% de IVA. |
| `reportes` | `ReporteGeneral` | `NewReporteGeneral(...)` | Consolida las facturas emitidas y audita los productos por debajo del stock mínimo. |

---

## 4. Decisiones de Diseño

### 4.1. Receptores de Puntero (`*T`) vs. Receptores de Valor (`T`)

La elección entre receptor de puntero y receptor de valor sigue dos criterios técnicos: **mutabilidad del estado** y **eficiencia en memoria**.

* **Receptores de Puntero (`*Prenda`, `*Accesorio`, `*Inventario`, `*Venta`, `*ReporteGeneral`):**
  Se utilizan en todos los métodos que modifican los campos internos de la instancia original o agregan elementos a sus colecciones, evitando trabajar sobre copias temporales:
  * `SetPrecio(nuevoPrecio float64)` y `DescontarStock(cantidad int)`: alteran directamente el precio y el inventario de la entidad en memoria.
  * `RegistrarProducto(p Vendible)`, `AgregarItem(item ItemVenta)` y `Confirmar()`: actualizan el estado de las colecciones internas (`map` o `slice`) y marcan la orden como confirmada.
* **Receptores de Valor (`Prenda`, `Accesorio`, `ItemVenta`, `Venta`, `Factura`, `ReporteGeneral`):**
  Se emplean en métodos de solo lectura (getters y cálculos derivados) donde no se requiere alterar la instancia:
  * `Codigo()`, `Nombre()`, `Precio()`, `Stock()`, `SubtotalNeto()`, `GenerarDetalle()` y `GenerarReporteVentas()`.

---

### 4.2. Elección de Estructuras de Datos: `map` vs. `slice`

Cada colección del sistema responde al patrón de acceso requerido por el negocio:

* **`map[string]Vendible` en `Inventario`:**
  * **Justificación:** La operación crítica en el punto de venta es localizar un producto a partir de su código SKU (`"PRD-001"`, `"ACC-001"`) y evitar el registro de códigos duplicados. El `map` ofrece búsqueda e inserción directa en complejidad promedio $O(1)$.
  * **Ordenamiento determinista:** Dado que la iteración sobre un `map` en Go no garantiza orden, el método `ListarProductos()` extrae las claves, las ordena alfabéticamente con `sort.Strings` y retorna un `[]Vendible` consistente para reportes y consola.
* **`[]ItemVenta` en `Venta` y `[]*facturacion.Factura` en `ReporteGeneral`:**
  * **Justificación:** En una orden de compra y en el historial de facturación importa preservar el **orden cronológico** en que se agregan los artículos o se emiten los comprobantes. Además, un `slice` permite recorrer secuencialmente las líneas para acumular subtotales e impuestos.

---

### 4.3. Encapsulación al Estilo Go

Todos los campos de las estructuras están definidos con letra inicial minúscula (no exportados fuera de su paquete), impidiendo que `main.go` u otro paquete altere el estado sin pasar por las reglas de negocio:

1. **Getters idiomáticos:** En Go no se utiliza el prefijo `Get`. Los métodos de lectura llevan el nombre del atributo: `Precio()`, `Stock()`, `Cliente()`, `Total()`.
2. **Copia defensiva en colecciones:** El método `Venta.Items()` devuelve una copia (`copy`) del slice interno `v.items` para evitar que código externo modifique las líneas de una venta desde fuera del paquete.
3. **Setters validados:** Métodos como `SetPrecio()` y `SetDescuento()` reciben punteros, validan rangos válidos (`precio > 0`, `0 <= descuento <= 100`) y rechazan valores corruptos antes de asignar.

---

### 4.4. Manejo de Errores (`error`)

En lugar de excepciones, Go trata los errores como valores explícitos que obligan al llamador a verificar cada operación crítica:

* **Validación en constructores:** `NewPrenda`, `NewAccesorio`, `NewItemVenta`, `NewVenta`, `NewFactura` y `NewReporteGeneral` devuelven `(*Tipo, error)` si reciben cadenas vacías, precios menores o iguales a cero, cantidades inválidas o ventas sin confirmar.
* **Prevención de sobreventa y atomicidad en `Venta.Confirmar()`:**
  * `AgregarItem` verifica la suma acumulada del mismo SKU dentro del carrito frente al `Stock()` disponible.
  * `Confirmar()` ejecuta una validación en **dos fases**: primero comprueba que todos los artículos tengan existencias suficientes y, solo si la verificación completa es exitosa, ejecuta `DescontarStock()` sobre cada producto, evitando descuentos parciales ante fallos.
* **Verificación en `main.go`:** Cada llamada retorna `err` y es inspeccionada explícitamente, incluyendo casos de prueba donde se capturan errores esperados (precio negativo, código duplicado y exceso de stock) sin interrumpir la ejecución del sistema.

---

### 4.5. Interfaz `Vendible` y Polimorfismo

La interfaz `inventario.Vendible` desacopla la lógica comercial del tipo concreto de artículo vendido:

```go
type Vendible interface {
	Codigo() string
	Nombre() string
	Precio() float64
	Stock() int
	DescontarStock(cantidad int) error
	ReponerStock(cantidad int) error
	Detalle() string
}
```

* **Implementaciones concretas:** Tanto `Prenda` como `Accesorio` satisfacen implícitamente `Vendible` al implementar todos sus métodos, manteniendo cada uno sus propios atributos específicos (`talla` y `categoria` en `Prenda`; `material` y `esTallaUnica` en `Accesorio`) y su propio formato en `Detalle()`.
* **Uso polimórfico:**
  * `Inventario` almacena ambas estructuras en un mismo `map[string]Vendible`.
  * `ItemVenta` acepta cualquier `Vendible`, permitiendo que una misma `Venta` y una misma `Factura` procesen prendas y accesorios de forma uniforme.
  * `ReporteGeneral.GenerarAlertaInventario()` recorre polimórficamente el catálogo invocando `Stock()` y `Codigo()` sin distinguir entre tipos concretos.

---

## 5. Instrucciones de Ejecución

### Requisitos
* **Go 1.22** o superior instalado en el sistema.

### Comandos en Terminal (Windows PowerShell / CMD)

1. Situarse en el directorio del proyecto:
   ```powershell
   cd tienda-ropa
   ```

2. Verificar formato y análisis estático del código:
   ```powershell
   go fmt ./...
   go vet ./...
   ```

3. Compilar y ejecutar la demostración completa del sistema:
   ```powershell
   go run .
   ```

### Flujo Demostrado al Ejecutar `go run .`
1. Inicialización del `Inventario` y del `ReporteGeneral` (con umbral de alerta de stock en `<= 3` unidades).
2. Registro polimórfico de `Prenda` (`PRD-001`, `PRD-002`) y `Accesorio` (`ACC-001`) y actualización controlada de precio mediante `SetPrecio`.
3. Captura controlada de errores de negocio (precio negativo y registro de SKU duplicado).
4. Procesamiento de la **Venta 1** (combinando prendas con descuento del 10% y accesorios), descuento automático de inventario y emisión de la **Factura 1** con IVA del 15%.
5. Procesamiento de la **Venta 2** con validación de stock insuficiente ante exceso de demanda, cierre exitoso de la compra y emisión de la **Factura 2**.
6. Impresión del **Reporte Consolidado de Ventas** y la **Auditoría de Inventario** con alertas de reposición.

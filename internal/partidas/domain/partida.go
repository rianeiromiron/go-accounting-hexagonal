package domain

import (
	"errors"
	"math"
	"strings"
)

// Partida es el agregado raíz: una partida contable con sus movimientos.
// No se puede tener un Movimiento suelto sin una Partida - por eso viven
// juntos en el mismo paquete de dominio.
type Partida struct {
	ID          int
	Cliente     int // 0 significa "sin cliente asignado"
	Proveedor   int // 0 significa "sin proveedor asignado"
	Descripcion string
	Documento   string
	Movimientos []Movimiento
}

// PartidaResumen es el modelo de lectura usado en la vista de consulta
// (join de partidas con clientes/proveedores). No es el agregado completo,
// es una proyección para mostrar en pantalla.
type PartidaResumen struct {
	ID               int
	ClienteProveedor string
	Descripcion      string
	Documento        string
}

var (
	ErrMovimientosInsuficientes = errors.New("una partida debe tener al menos dos movimientos")
	ErrPartidaNoCuadra          = errors.New("la suma del debe debe ser igual a la suma del haber (partida doble)")
)

// margenRedondeo tolera diferencias de centavos por redondeo de punto flotante.
const margenRedondeo = 0.005

// NewPartida valida y construye una Partida con sus movimientos.
// Reglas de negocio:
//   - Debe tener al menos 2 movimientos (una partida doble necesita mínimo un debe y un haber)
//   - La suma total de "debe" debe igualar la suma total de "haber"
//
// Cliente y proveedor pueden coexistir sin problema (no son mutuamente excluyentes).
func NewPartida(cliente, proveedor int, descripcion, documento string, movimientos []Movimiento) (Partida, error) {
	if len(movimientos) < 2 {
		return Partida{}, ErrMovimientosInsuficientes
	}

	var totalDebe, totalHaber float64
	for _, m := range movimientos {
		totalDebe += m.Debe
		totalHaber += m.Haber
	}
	if math.Abs(totalDebe-totalHaber) > margenRedondeo {
		return Partida{}, ErrPartidaNoCuadra
	}

	if cliente < 0 {
		cliente = 0
	}
	if proveedor < 0 {
		proveedor = 0
	}

	return Partida{
		Cliente:     cliente,
		Proveedor:   proveedor,
		Descripcion: strings.TrimSpace(descripcion),
		Documento:   strings.TrimSpace(documento),
		Movimientos: movimientos,
	}, nil
}

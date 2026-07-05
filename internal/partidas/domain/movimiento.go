package domain

import (
	"errors"
	"strings"
)

// Movimiento representa una línea dentro de una partida contable.
type Movimiento struct {
	ID          int
	PartidaID   int
	Cuenta      string
	Descripcion string
	Debe        float64
	Haber       float64
}

var (
	ErrCuentaRequerida    = errors.New("el código de cuenta del movimiento es obligatorio")
	ErrDebeHaberExclusivo = errors.New("cada movimiento debe tener solo 'debe' o solo 'haber', no ambos ni ninguno")
	ErrMontoNegativo      = errors.New("los montos de debe y haber no pueden ser negativos")
)

// NewMovimiento valida y construye un Movimiento.
// Regla de negocio: exactamente uno de (debe, haber) debe ser mayor que cero.
func NewMovimiento(cuenta, descripcion string, debe, haber float64) (Movimiento, error) {
	cuenta = strings.TrimSpace(cuenta)
	descripcion = strings.TrimSpace(descripcion)

	if cuenta == "" {
		return Movimiento{}, ErrCuentaRequerida
	}
	if debe < 0 || haber < 0 {
		return Movimiento{}, ErrMontoNegativo
	}

	tieneDebe := debe > 0
	tieneHaber := haber > 0
	if tieneDebe == tieneHaber { // ambos true (los dos tienen valor) o ambos false (ninguno tiene valor)
		return Movimiento{}, ErrDebeHaberExclusivo
	}

	return Movimiento{
		Cuenta:      cuenta,
		Descripcion: descripcion,
		Debe:        debe,
		Haber:       haber,
	}, nil
}

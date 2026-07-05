package domain

import "testing"

func TestNewMovimiento_ValidoConDebe(t *testing.T) {
	m, err := NewMovimiento("101", "Compra de caja", 100.0, 0)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if m.Debe != 100.0 || m.Haber != 0 {
		t.Fatalf("movimiento incorrecto: %+v", m)
	}
}

func TestNewMovimiento_ValidoConHaber(t *testing.T) {
	m, err := NewMovimiento("201", "Abono a proveedor", 0, 100.0)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if m.Haber != 100.0 || m.Debe != 0 {
		t.Fatalf("movimiento incorrecto: %+v", m)
	}
}

func TestNewMovimiento_CuentaVacia(t *testing.T) {
	_, err := NewMovimiento("", "desc", 100.0, 0)
	if err != ErrCuentaRequerida {
		t.Fatalf("se esperaba ErrCuentaRequerida, se obtuvo: %v", err)
	}
}

func TestNewMovimiento_AmbosConValor(t *testing.T) {
	_, err := NewMovimiento("101", "desc", 100.0, 50.0)
	if err != ErrDebeHaberExclusivo {
		t.Fatalf("se esperaba ErrDebeHaberExclusivo, se obtuvo: %v", err)
	}
}

func TestNewMovimiento_NingunoConValor(t *testing.T) {
	_, err := NewMovimiento("101", "desc", 0, 0)
	if err != ErrDebeHaberExclusivo {
		t.Fatalf("se esperaba ErrDebeHaberExclusivo, se obtuvo: %v", err)
	}
}

func TestNewMovimiento_MontoNegativo(t *testing.T) {
	_, err := NewMovimiento("101", "desc", -50.0, 0)
	if err != ErrMontoNegativo {
		t.Fatalf("se esperaba ErrMontoNegativo, se obtuvo: %v", err)
	}
}

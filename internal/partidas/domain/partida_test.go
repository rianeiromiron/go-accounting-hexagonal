package domain

import "testing"

func movimientoValido(t *testing.T, cuenta string, debe, haber float64) Movimiento {
	t.Helper()
	m, err := NewMovimiento(cuenta, "desc", debe, haber)
	if err != nil {
		t.Fatalf("movimiento de prueba inválido: %v", err)
	}
	return m
}

func TestNewPartida_Cuadrada(t *testing.T) {
	movimientos := []Movimiento{
		movimientoValido(t, "101", 100.0, 0),
		movimientoValido(t, "201", 0, 100.0),
	}
	p, err := NewPartida(0, 0, "Compra de suministros", "FAC-001", movimientos)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if len(p.Movimientos) != 2 {
		t.Fatalf("se esperaban 2 movimientos, se obtuvieron %d", len(p.Movimientos))
	}
}

func TestNewPartida_NoCuadra(t *testing.T) {
	movimientos := []Movimiento{
		movimientoValido(t, "101", 100.0, 0),
		movimientoValido(t, "201", 0, 90.0),
	}
	_, err := NewPartida(0, 0, "desc", "FAC-001", movimientos)
	if err != ErrPartidaNoCuadra {
		t.Fatalf("se esperaba ErrPartidaNoCuadra, se obtuvo: %v", err)
	}
}

func TestNewPartida_ToleraRedondeoDeCentavos(t *testing.T) {
	movimientos := []Movimiento{
		movimientoValido(t, "101", 100.001, 0),
		movimientoValido(t, "201", 0, 100.0),
	}
	_, err := NewPartida(0, 0, "desc", "FAC-001", movimientos)
	if err != nil {
		t.Fatalf("una diferencia de fracción de centavo debe tolerarse: %v", err)
	}
}

func TestNewPartida_MenosDeDosMovimientos(t *testing.T) {
	movimientos := []Movimiento{
		movimientoValido(t, "101", 100.0, 0),
	}
	_, err := NewPartida(0, 0, "desc", "FAC-001", movimientos)
	if err != ErrMovimientosInsuficientes {
		t.Fatalf("se esperaba ErrMovimientosInsuficientes, se obtuvo: %v", err)
	}
}

func TestNewPartida_SinMovimientos(t *testing.T) {
	_, err := NewPartida(0, 0, "desc", "FAC-001", nil)
	if err != ErrMovimientosInsuficientes {
		t.Fatalf("se esperaba ErrMovimientosInsuficientes, se obtuvo: %v", err)
	}
}

func TestNewPartida_PuedeTenerClienteYProveedorALaVez(t *testing.T) {
	movimientos := []Movimiento{
		movimientoValido(t, "101", 50.0, 0),
		movimientoValido(t, "201", 0, 50.0),
	}
	p, err := NewPartida(5, 7, "desc", "FAC-002", movimientos)
	if err != nil {
		t.Fatalf("cliente y proveedor simultáneos deben ser permitidos: %v", err)
	}
	if p.Cliente != 5 || p.Proveedor != 7 {
		t.Fatalf("cliente/proveedor no se preservaron: %+v", p)
	}
}

func TestNewPartida_MultiplesMovimientosBalanceados(t *testing.T) {
	// Una partida con más de un débito y más de un crédito también debe cuadrar.
	movimientos := []Movimiento{
		movimientoValido(t, "101", 60.0, 0),
		movimientoValido(t, "102", 40.0, 0),
		movimientoValido(t, "201", 0, 100.0),
	}
	_, err := NewPartida(0, 0, "desc", "FAC-003", movimientos)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
}

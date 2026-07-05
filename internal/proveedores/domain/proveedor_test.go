package domain

import "testing"

func TestNewProveedor_Valido(t *testing.T) {
	p, err := NewProveedor("Distribuidora XYZ", "12345678-9", "Zona 4", "12345678", "ventas@xyz.com")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if p.Nombre != "Distribuidora XYZ" || p.NIT != "12345678-9" {
		t.Fatalf("proveedor construido incorrectamente: %+v", p)
	}
}

func TestNewProveedor_NITConK(t *testing.T) {
	_, err := NewProveedor("Distribuidora XYZ", "1234567-K", "", "", "")
	if err != nil {
		t.Fatalf("NIT con verificador K debe ser válido: %v", err)
	}
}

func TestNewProveedor_NombreVacio(t *testing.T) {
	_, err := NewProveedor("", "12345678-9", "", "", "")
	if err != ErrNombreRequerido {
		t.Fatalf("se esperaba ErrNombreRequerido, se obtuvo: %v", err)
	}
}

func TestNewProveedor_NITVacio(t *testing.T) {
	_, err := NewProveedor("Distribuidora XYZ", "", "", "", "")
	if err != ErrNITRequerido {
		t.Fatalf("se esperaba ErrNITRequerido, se obtuvo: %v", err)
	}
}

func TestNewProveedor_NITInvalido(t *testing.T) {
	_, err := NewProveedor("Distribuidora XYZ", "123456789", "", "", "")
	if err != ErrNITInvalido {
		t.Fatalf("se esperaba ErrNITInvalido, se obtuvo: %v", err)
	}
}

func TestNewProveedor_EmailInvalido(t *testing.T) {
	_, err := NewProveedor("Distribuidora XYZ", "12345678-9", "", "", "no-es-email")
	if err != ErrEmailInvalido {
		t.Fatalf("se esperaba ErrEmailInvalido, se obtuvo: %v", err)
	}
}

func TestNewProveedor_TelefonoConFormato(t *testing.T) {
	p, err := NewProveedor("Distribuidora XYZ", "12345678-9", "", "+502 1234-5678", "")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if p.Telefono != "50212345678" {
		t.Fatalf("se esperaba teléfono limpio, se obtuvo %q", p.Telefono)
	}
}

func TestNewProveedor_TelefonoInvalido(t *testing.T) {
	_, err := NewProveedor("Distribuidora XYZ", "12345678-9", "", "abc123", "")
	if err != ErrTelefonoInvalido {
		t.Fatalf("se esperaba ErrTelefonoInvalido, se obtuvo: %v", err)
	}
}

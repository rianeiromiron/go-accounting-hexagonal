package domain

import "testing"

func TestNewCliente_Valido(t *testing.T) {
	c, err := NewCliente("Juan Pérez", "12345678-9", "Zona 10", "12345678", "juan@example.com")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if c.Nombre != "Juan Pérez" || c.NIT != "12345678-9" {
		t.Fatalf("cliente construido incorrectamente: %+v", c)
	}
}

func TestNewCliente_NITConK(t *testing.T) {
	_, err := NewCliente("Juan Pérez", "1234567-K", "", "", "")
	if err != nil {
		t.Fatalf("NIT con verificador K debe ser válido, se obtuvo: %v", err)
	}
}

func TestNewCliente_NombreVacio(t *testing.T) {
	_, err := NewCliente("", "12345678-9", "", "", "")
	if err != ErrNombreRequerido {
		t.Fatalf("se esperaba ErrNombreRequerido, se obtuvo: %v", err)
	}
}

func TestNewCliente_NITVacio(t *testing.T) {
	_, err := NewCliente("Juan Pérez", "", "", "", "")
	if err != ErrNITRequerido {
		t.Fatalf("se esperaba ErrNITRequerido, se obtuvo: %v", err)
	}
}

func TestNewCliente_NITSinGuion(t *testing.T) {
	_, err := NewCliente("Juan Pérez", "123456789", "", "", "")
	if err != ErrNITInvalido {
		t.Fatalf("se esperaba ErrNITInvalido, se obtuvo: %v", err)
	}
}

func TestNewCliente_NITVerificadorInvalido(t *testing.T) {
	_, err := NewCliente("Juan Pérez", "12345678-X", "", "", "")
	if err != ErrNITInvalido {
		t.Fatalf("se esperaba ErrNITInvalido (verificador solo puede ser 0-9 o K), se obtuvo: %v", err)
	}
}

func TestNewCliente_EmailOpcional(t *testing.T) {
	c, err := NewCliente("Juan Pérez", "12345678-9", "", "", "")
	if err != nil {
		t.Fatalf("email vacío no debe generar error: %v", err)
	}
	if c.Email != "" {
		t.Fatalf("se esperaba email vacío")
	}
}

func TestNewCliente_EmailInvalido(t *testing.T) {
	_, err := NewCliente("Juan Pérez", "12345678-9", "", "", "no-es-un-email")
	if err != ErrEmailInvalido {
		t.Fatalf("se esperaba ErrEmailInvalido, se obtuvo: %v", err)
	}
}

func TestNewCliente_TelefonoOpcional(t *testing.T) {
	_, err := NewCliente("Juan Pérez", "12345678-9", "", "", "")
	if err != nil {
		t.Fatalf("teléfono vacío no debe generar error: %v", err)
	}
}

func TestNewCliente_TelefonoConFormato(t *testing.T) {
	c, err := NewCliente("Juan Pérez", "12345678-9", "", "+502 1234-5678", "")
	if err != nil {
		t.Fatalf("teléfono con +502, espacios y guión debe limpiarse y ser válido: %v", err)
	}
	if c.Telefono != "50212345678" {
		t.Fatalf("se esperaba teléfono limpio '50212345678', se obtuvo %q", c.Telefono)
	}
}

func TestNewCliente_TelefonoInvalido(t *testing.T) {
	_, err := NewCliente("Juan Pérez", "12345678-9", "", "abc123", "")
	if err != ErrTelefonoInvalido {
		t.Fatalf("se esperaba ErrTelefonoInvalido, se obtuvo: %v", err)
	}
}

func TestNewCliente_TelefonoDemasiadoCorto(t *testing.T) {
	_, err := NewCliente("Juan Pérez", "12345678-9", "", "1234", "")
	if err != ErrTelefonoInvalido {
		t.Fatalf("se esperaba ErrTelefonoInvalido, se obtuvo: %v", err)
	}
}

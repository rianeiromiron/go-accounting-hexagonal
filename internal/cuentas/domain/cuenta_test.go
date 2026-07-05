package domain

import "testing"

func TestNewCuenta_Valida(t *testing.T) {
	c, err := NewCuenta("101", "Caja General", "A")
	if err != nil {
		t.Fatalf("no se esperaba error, se obtuvo: %v", err)
	}
	if c.Codigo != "101" || c.Descripcion != "Caja General" || c.Tipo != "A" {
		t.Fatalf("cuenta construida incorrectamente: %+v", c)
	}
}

func TestNewCuenta_TipoSoloTomaPrimerCaracter(t *testing.T) {
	c, err := NewCuenta("101", "Caja General", "Activo")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if c.Tipo != "A" {
		t.Fatalf("se esperaba tipo 'A', se obtuvo %q", c.Tipo)
	}
}

func TestNewCuenta_CodigoVacio(t *testing.T) {
	_, err := NewCuenta("", "Caja General", "A")
	if err != ErrCodigoInvalido {
		t.Fatalf("se esperaba ErrCodigoInvalido, se obtuvo: %v", err)
	}
}

func TestNewCuenta_CodigoDemasiadoLargo(t *testing.T) {
	codigoLargo := "123456789012345678901" // 21 caracteres
	_, err := NewCuenta(codigoLargo, "Caja General", "A")
	if err != ErrCodigoInvalido {
		t.Fatalf("se esperaba ErrCodigoInvalido, se obtuvo: %v", err)
	}
}

func TestNewCuenta_DescripcionVacia(t *testing.T) {
	_, err := NewCuenta("101", "", "A")
	if err != ErrDescripcionRequerida {
		t.Fatalf("se esperaba ErrDescripcionRequerida, se obtuvo: %v", err)
	}
}

func TestNewCuenta_TipoVacio(t *testing.T) {
	_, err := NewCuenta("101", "Caja General", "")
	if err != ErrTipoRequerido {
		t.Fatalf("se esperaba ErrTipoRequerido, se obtuvo: %v", err)
	}
}

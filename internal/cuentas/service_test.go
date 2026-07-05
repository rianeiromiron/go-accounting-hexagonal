package cuentas

import (
	"testing"

	"contabilidad/internal/cuentas/domain"
)

// repositorioFalso es un ports.Repository en memoria, usado solo para tests.
// Esto es lo que gana con arquitectura hexagonal: probar la lógica del Service
// sin necesidad de una base de datos MySQL real corriendo.
type repositorioFalso struct {
	cuentas map[string]domain.Cuenta
}

func nuevoRepositorioFalso() *repositorioFalso {
	return &repositorioFalso{cuentas: make(map[string]domain.Cuenta)}
}

func (r *repositorioFalso) Existe(codigo string) (bool, error) {
	_, ok := r.cuentas[codigo]
	return ok, nil
}

func (r *repositorioFalso) Guardar(c domain.Cuenta) error {
	r.cuentas[c.Codigo] = c
	return nil
}

func (r *repositorioFalso) Listar() ([]domain.Cuenta, error) {
	var lista []domain.Cuenta
	for _, c := range r.cuentas {
		lista = append(lista, c)
	}
	return lista, nil
}

func (r *repositorioFalso) ActualizarDescripcion(codigo, nuevaDescripcion string) error {
	c, ok := r.cuentas[codigo]
	if !ok {
		return nil
	}
	c.Descripcion = nuevaDescripcion
	r.cuentas[codigo] = c
	return nil
}

func (r *repositorioFalso) Eliminar(codigo string) error {
	delete(r.cuentas, codigo)
	return nil
}

func TestCrearCuenta_Exitosa(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo)

	cuenta, err := service.CrearCuenta("101", "Caja General", "A")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if cuenta.Codigo != "101" {
		t.Fatalf("código incorrecto: %s", cuenta.Codigo)
	}

	existe, _ := repo.Existe("101")
	if !existe {
		t.Fatal("se esperaba que la cuenta quedara guardada en el repositorio")
	}
}

func TestCrearCuenta_Duplicada(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo)

	if _, err := service.CrearCuenta("101", "Caja General", "A"); err != nil {
		t.Fatalf("no se esperaba error en la primera creación: %v", err)
	}

	_, err := service.CrearCuenta("101", "Otra Descripción", "A")
	if err != ErrCuentaDuplicada {
		t.Fatalf("se esperaba ErrCuentaDuplicada, se obtuvo: %v", err)
	}
}

func TestCrearCuenta_ValidacionDelDominioSePropaga(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo)

	_, err := service.CrearCuenta("", "Caja General", "A")
	if err != domain.ErrCodigoInvalido {
		t.Fatalf("se esperaba ErrCodigoInvalido, se obtuvo: %v", err)
	}
}

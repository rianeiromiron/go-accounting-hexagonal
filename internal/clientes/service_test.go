package clientes

import (
	"testing"

	"contabilidad/internal/clientes/domain"
)

type repositorioFalso struct {
	clientes map[int]domain.Cliente
	nextID   int
}

func nuevoRepositorioFalso() *repositorioFalso {
	return &repositorioFalso{clientes: make(map[int]domain.Cliente), nextID: 1}
}

func (r *repositorioFalso) Guardar(c domain.Cliente) (int, error) {
	c.ID = r.nextID
	r.clientes[c.ID] = c
	r.nextID++
	return c.ID, nil
}

func (r *repositorioFalso) Listar() ([]domain.Cliente, error) {
	var lista []domain.Cliente
	for _, c := range r.clientes {
		lista = append(lista, c)
	}
	return lista, nil
}

func (r *repositorioFalso) BuscarPorID(id int) (domain.Cliente, error) {
	return r.clientes[id], nil
}

func (r *repositorioFalso) Actualizar(c domain.Cliente) error {
	r.clientes[c.ID] = c
	return nil
}

func (r *repositorioFalso) Eliminar(id int) error {
	delete(r.clientes, id)
	return nil
}

func (r *repositorioFalso) ExistePorNIT(nit string, excludeID int) (bool, error) {
	for _, c := range r.clientes {
		if c.NIT == nit && c.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

// usoFalso simula el chequeo de "¿este cliente tiene partidas asociadas?"
// sin depender del módulo de partidas ni de MySQL.
type usoFalso struct {
	clientesEnUso map[int]bool
}

func nuevoUsoFalso() *usoFalso {
	return &usoFalso{clientesEnUso: make(map[int]bool)}
}

func (u *usoFalso) ExisteParaCliente(clienteID int) (bool, error) {
	return u.clientesEnUso[clienteID], nil
}

func TestCrearCliente_Exitoso(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo, nuevoUsoFalso())

	c, err := service.CrearCliente("Ana López", "87654321-0", "Zona 1", "", "")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if c.ID == 0 {
		t.Fatal("se esperaba que el repositorio asignara un ID")
	}
}

func TestCrearCliente_ValidacionDelDominioSePropaga(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo, nuevoUsoFalso())

	_, err := service.CrearCliente("Ana López", "sin-formato", "", "", "")
	if err != domain.ErrNITInvalido {
		t.Fatalf("se esperaba ErrNITInvalido, se obtuvo: %v", err)
	}
}

func TestActualizarCliente_ValidaAntesDeGuardar(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo, nuevoUsoFalso())

	c, _ := service.CrearCliente("Ana López", "87654321-0", "", "", "")

	err := service.ActualizarCliente(c.ID, "", "87654321-0", "", "", "")
	if err != domain.ErrNombreRequerido {
		t.Fatalf("se esperaba ErrNombreRequerido, se obtuvo: %v", err)
	}
}

func TestCrearCliente_NITDuplicado(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo, nuevoUsoFalso())

	if _, err := service.CrearCliente("Ana López", "87654321-0", "", "", ""); err != nil {
		t.Fatalf("no se esperaba error en la primera creación: %v", err)
	}

	_, err := service.CrearCliente("Otro Cliente", "87654321-0", "", "", "")
	if err != ErrNITDuplicado {
		t.Fatalf("se esperaba ErrNITDuplicado, se obtuvo: %v", err)
	}
}

func TestActualizarCliente_PermiteConservarSuPropioNIT(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo, nuevoUsoFalso())

	c, _ := service.CrearCliente("Ana López", "87654321-0", "", "", "")

	err := service.ActualizarCliente(c.ID, "Ana López Actualizada", "87654321-0", "", "", "")
	if err != nil {
		t.Fatalf("no se esperaba error al conservar su propio NIT: %v", err)
	}
}

func TestActualizarCliente_NITDuplicadoDeOtroCliente(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo, nuevoUsoFalso())

	c1, _ := service.CrearCliente("Ana López", "87654321-0", "", "", "")
	_, _ = service.CrearCliente("Carlos Ruiz", "11111111-1", "", "", "")

	err := service.ActualizarCliente(c1.ID, "Ana López", "11111111-1", "", "", "")
	if err != ErrNITDuplicado {
		t.Fatalf("se esperaba ErrNITDuplicado, se obtuvo: %v", err)
	}
}

func TestEliminarCliente_Exitoso(t *testing.T) {
	repo := nuevoRepositorioFalso()
	uso := nuevoUsoFalso()
	service := NewService(repo, uso)

	c, _ := service.CrearCliente("Ana López", "87654321-0", "", "", "")

	if err := service.Eliminar(c.ID); err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
}

func TestEliminarCliente_RechazaSiTienePartidasAsociadas(t *testing.T) {
	repo := nuevoRepositorioFalso()
	uso := nuevoUsoFalso()
	service := NewService(repo, uso)

	c, _ := service.CrearCliente("Ana López", "87654321-0", "", "", "")
	uso.clientesEnUso[c.ID] = true

	err := service.Eliminar(c.ID)
	if err != ErrClienteEnUso {
		t.Fatalf("se esperaba ErrClienteEnUso, se obtuvo: %v", err)
	}

	if _, existe := repo.clientes[c.ID]; !existe {
		t.Fatal("el cliente no debía eliminarse mientras tiene partidas asociadas")
	}
}

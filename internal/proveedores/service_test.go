package proveedores

import (
	"testing"

	"contabilidad/internal/proveedores/domain"
)

type repositorioFalso struct {
	proveedores map[int]domain.Proveedor
	nextID      int
}

func nuevoRepositorioFalso() *repositorioFalso {
	return &repositorioFalso{proveedores: make(map[int]domain.Proveedor), nextID: 1}
}

func (r *repositorioFalso) Guardar(p domain.Proveedor) (int, error) {
	p.ID = r.nextID
	r.proveedores[p.ID] = p
	r.nextID++
	return p.ID, nil
}

func (r *repositorioFalso) Listar() ([]domain.Proveedor, error) {
	var lista []domain.Proveedor
	for _, p := range r.proveedores {
		lista = append(lista, p)
	}
	return lista, nil
}

func (r *repositorioFalso) BuscarPorID(id int) (domain.Proveedor, error) {
	return r.proveedores[id], nil
}

func (r *repositorioFalso) Actualizar(p domain.Proveedor) error {
	r.proveedores[p.ID] = p
	return nil
}

func (r *repositorioFalso) Eliminar(id int) error {
	delete(r.proveedores, id)
	return nil
}

func (r *repositorioFalso) ExistePorNIT(nit string, excludeID int) (bool, error) {
	for _, p := range r.proveedores {
		if p.NIT == nit && p.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

// usoFalso simula el chequeo de "¿este proveedor tiene partidas asociadas?"
// sin depender del módulo de partidas ni de MySQL.
type usoFalso struct {
	proveedoresEnUso map[int]bool
}

func nuevoUsoFalso() *usoFalso {
	return &usoFalso{proveedoresEnUso: make(map[int]bool)}
}

func (u *usoFalso) ExisteParaProveedor(proveedorID int) (bool, error) {
	return u.proveedoresEnUso[proveedorID], nil
}

func TestCrearProveedor_Exitoso(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo, nuevoUsoFalso())

	p, err := service.CrearProveedor("Distribuidora XYZ", "87654321-0", "", "", "")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if p.ID == 0 {
		t.Fatal("se esperaba que el repositorio asignara un ID")
	}
}

func TestCrearProveedor_ValidacionDelDominioSePropaga(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo, nuevoUsoFalso())

	_, err := service.CrearProveedor("Distribuidora XYZ", "sin-formato", "", "", "")
	if err != domain.ErrNITInvalido {
		t.Fatalf("se esperaba ErrNITInvalido, se obtuvo: %v", err)
	}
}

func TestCrearProveedor_NITDuplicado(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo, nuevoUsoFalso())

	if _, err := service.CrearProveedor("Distribuidora XYZ", "87654321-0", "", "", ""); err != nil {
		t.Fatalf("no se esperaba error en la primera creación: %v", err)
	}

	_, err := service.CrearProveedor("Otro Proveedor", "87654321-0", "", "", "")
	if err != ErrNITDuplicado {
		t.Fatalf("se esperaba ErrNITDuplicado, se obtuvo: %v", err)
	}
}

func TestActualizarProveedor_PermiteConservarSuPropioNIT(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo, nuevoUsoFalso())

	p, _ := service.CrearProveedor("Distribuidora XYZ", "87654321-0", "", "", "")

	err := service.ActualizarProveedor(p.ID, "Distribuidora XYZ Renovada", "87654321-0", "", "", "")
	if err != nil {
		t.Fatalf("no se esperaba error al conservar su propio NIT: %v", err)
	}
}

func TestActualizarProveedor_NITDuplicadoDeOtro(t *testing.T) {
	repo := nuevoRepositorioFalso()
	service := NewService(repo, nuevoUsoFalso())

	p1, _ := service.CrearProveedor("Distribuidora XYZ", "87654321-0", "", "", "")
	_, _ = service.CrearProveedor("Proveedor Dos", "11111111-1", "", "", "")

	err := service.ActualizarProveedor(p1.ID, "Distribuidora XYZ", "11111111-1", "", "", "")
	if err != ErrNITDuplicado {
		t.Fatalf("se esperaba ErrNITDuplicado, se obtuvo: %v", err)
	}
}

func TestEliminarProveedor_Exitoso(t *testing.T) {
	repo := nuevoRepositorioFalso()
	uso := nuevoUsoFalso()
	service := NewService(repo, uso)

	p, _ := service.CrearProveedor("Distribuidora XYZ", "87654321-0", "", "", "")

	if err := service.Eliminar(p.ID); err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
}

func TestEliminarProveedor_RechazaSiTienePartidasAsociadas(t *testing.T) {
	repo := nuevoRepositorioFalso()
	uso := nuevoUsoFalso()
	service := NewService(repo, uso)

	p, _ := service.CrearProveedor("Distribuidora XYZ", "87654321-0", "", "", "")
	uso.proveedoresEnUso[p.ID] = true

	err := service.Eliminar(p.ID)
	if err != ErrProveedorEnUso {
		t.Fatalf("se esperaba ErrProveedorEnUso, se obtuvo: %v", err)
	}

	if _, existe := repo.proveedores[p.ID]; !existe {
		t.Fatal("el proveedor no debía eliminarse mientras tiene partidas asociadas")
	}
}

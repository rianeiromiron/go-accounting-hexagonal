package proveedores

import (
	"errors"

	"contabilidad/internal/proveedores/domain"
	"contabilidad/internal/proveedores/ports"
)

// ErrNITDuplicado se devuelve cuando ya existe otro proveedor con el mismo NIT.
var ErrNITDuplicado = errors.New("ya existe un proveedor con este NIT")

// ErrProveedorEnUso se devuelve cuando se intenta eliminar un proveedor que
// tiene partidas contables asociadas.
var ErrProveedorEnUso = errors.New("no se puede eliminar el proveedor porque tiene partidas asociadas")

type Service struct {
	repo ports.Repository
	uso  ports.UsoEnPartidas
}

func NewService(repo ports.Repository, uso ports.UsoEnPartidas) *Service {
	return &Service{repo: repo, uso: uso}
}

func (s *Service) CrearProveedor(nombre, nit, direccion, telefono, email string) (domain.Proveedor, error) {
	proveedor, err := domain.NewProveedor(nombre, nit, direccion, telefono, email)
	if err != nil {
		return domain.Proveedor{}, err
	}

	existe, err := s.repo.ExistePorNIT(proveedor.NIT, 0)
	if err != nil {
		return domain.Proveedor{}, err
	}
	if existe {
		return domain.Proveedor{}, ErrNITDuplicado
	}

	id, err := s.repo.Guardar(proveedor)
	if err != nil {
		return domain.Proveedor{}, err
	}
	proveedor.ID = id
	return proveedor, nil
}

func (s *Service) Listar() ([]domain.Proveedor, error) {
	return s.repo.Listar()
}

func (s *Service) ObtenerParaEditar(id int) (domain.Proveedor, error) {
	return s.repo.BuscarPorID(id)
}

func (s *Service) ActualizarProveedor(id int, nombre, nit, direccion, telefono, email string) error {
	proveedor, err := domain.NewProveedor(nombre, nit, direccion, telefono, email)
	if err != nil {
		return err
	}

	existe, err := s.repo.ExistePorNIT(proveedor.NIT, id)
	if err != nil {
		return err
	}
	if existe {
		return ErrNITDuplicado
	}

	proveedor.ID = id
	return s.repo.Actualizar(proveedor)
}

func (s *Service) Eliminar(id int) error {
	enUso, err := s.uso.ExisteParaProveedor(id)
	if err != nil {
		return err
	}
	if enUso {
		return ErrProveedorEnUso
	}
	return s.repo.Eliminar(id)
}

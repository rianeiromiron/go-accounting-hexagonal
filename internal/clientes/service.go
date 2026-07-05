package clientes

import (
	"errors"

	"contabilidad/internal/clientes/domain"
	"contabilidad/internal/clientes/ports"
)

// ErrNITDuplicado se devuelve cuando ya existe otro cliente con el mismo NIT.
var ErrNITDuplicado = errors.New("ya existe un cliente con este NIT")

// ErrClienteEnUso se devuelve cuando se intenta eliminar un cliente que
// tiene partidas contables asociadas.
var ErrClienteEnUso = errors.New("no se puede eliminar el cliente porque tiene partidas asociadas")

type Service struct {
	repo ports.Repository
	uso  ports.UsoEnPartidas
}

func NewService(repo ports.Repository, uso ports.UsoEnPartidas) *Service {
	return &Service{repo: repo, uso: uso}
}

func (s *Service) CrearCliente(nombre, nit, direccion, telefono, email string) (domain.Cliente, error) {
	cliente, err := domain.NewCliente(nombre, nit, direccion, telefono, email)
	if err != nil {
		return domain.Cliente{}, err
	}

	existe, err := s.repo.ExistePorNIT(cliente.NIT, 0)
	if err != nil {
		return domain.Cliente{}, err
	}
	if existe {
		return domain.Cliente{}, ErrNITDuplicado
	}

	id, err := s.repo.Guardar(cliente)
	if err != nil {
		return domain.Cliente{}, err
	}
	cliente.ID = id
	return cliente, nil
}

func (s *Service) Listar() ([]domain.Cliente, error) {
	return s.repo.Listar()
}

func (s *Service) ObtenerParaEditar(id int) (domain.Cliente, error) {
	return s.repo.BuscarPorID(id)
}

func (s *Service) ActualizarCliente(id int, nombre, nit, direccion, telefono, email string) error {
	cliente, err := domain.NewCliente(nombre, nit, direccion, telefono, email)
	if err != nil {
		return err
	}

	existe, err := s.repo.ExistePorNIT(cliente.NIT, id)
	if err != nil {
		return err
	}
	if existe {
		return ErrNITDuplicado
	}

	cliente.ID = id
	return s.repo.Actualizar(cliente)
}

func (s *Service) Eliminar(id int) error {
	enUso, err := s.uso.ExisteParaCliente(id)
	if err != nil {
		return err
	}
	if enUso {
		return ErrClienteEnUso
	}
	return s.repo.Eliminar(id)
}

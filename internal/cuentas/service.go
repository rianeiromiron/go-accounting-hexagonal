package cuentas

import (
	"errors"

	"contabilidad/internal/cuentas/domain"
	"contabilidad/internal/cuentas/ports"
)

// ErrCuentaDuplicada se devuelve cuando ya existe una cuenta con ese código.
// Es la misma regla que tenías en InsertarCuenta (SELECT codigo ... antes del INSERT).
var ErrCuentaDuplicada = errors.New("ya existe una cuenta con ese código")

// Service orquesta las reglas de negocio usando el puerto (repository),
// sin depender de MySQL, HTTP, ni ninguna tecnología concreta.
type Service struct {
	repo ports.Repository
}

func NewService(repo ports.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CrearCuenta(codigo, descripcion, tipo string) (domain.Cuenta, error) {
	cuenta, err := domain.NewCuenta(codigo, descripcion, tipo)
	if err != nil {
		return domain.Cuenta{}, err
	}

	existe, err := s.repo.Existe(cuenta.Codigo)
	if err != nil {
		return domain.Cuenta{}, err
	}
	if existe {
		return domain.Cuenta{}, ErrCuentaDuplicada
	}

	if err := s.repo.Guardar(cuenta); err != nil {
		return domain.Cuenta{}, err
	}
	return cuenta, nil
}

func (s *Service) Listar() ([]domain.Cuenta, error) {
	return s.repo.Listar()
}

func (s *Service) ActualizarDescripcion(codigo, nuevaDescripcion string) error {
	if nuevaDescripcion == "" {
		return domain.ErrDescripcionRequerida
	}
	return s.repo.ActualizarDescripcion(codigo, nuevaDescripcion)
}

func (s *Service) Eliminar(codigo string) error {
	return s.repo.Eliminar(codigo)
}

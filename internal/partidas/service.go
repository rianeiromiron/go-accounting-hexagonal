package partidas

import (
	"errors"
	"fmt"

	"contabilidad/internal/partidas/domain"
	"contabilidad/internal/partidas/ports"
)

// MovimientoEntrada es la forma "cruda" en la que llegan los datos de cada
// línea desde el formulario, antes de convertirse en un domain.Movimiento validado.
type MovimientoEntrada struct {
	Cuenta      string
	Descripcion string
	Debe        float64
	Haber       float64
}

// ErrCuentaNoExiste se devuelve cuando un movimiento referencia un código
// de cuenta que no existe en el catálogo de cuentas.
type ErrCuentaNoExiste struct {
	Codigo string
}

func (e *ErrCuentaNoExiste) Error() string {
	return fmt.Sprintf("la cuenta '%s' no existe en el catálogo de cuentas", e.Codigo)
}

type Service struct {
	repo            ports.Repository
	cuentaValidator ports.CuentaValidator
}

func NewService(repo ports.Repository, cuentaValidator ports.CuentaValidator) *Service {
	return &Service{repo: repo, cuentaValidator: cuentaValidator}
}

func (s *Service) CrearPartida(cliente, proveedor int, descripcion, documento string, entradas []MovimientoEntrada) (domain.Partida, error) {
	movimientos := make([]domain.Movimiento, 0, len(entradas))

	for _, entrada := range entradas {
		m, err := domain.NewMovimiento(entrada.Cuenta, entrada.Descripcion, entrada.Debe, entrada.Haber)
		if err != nil {
			return domain.Partida{}, err
		}

		existe, err := s.cuentaValidator.Existe(m.Cuenta)
		if err != nil {
			return domain.Partida{}, err
		}
		if !existe {
			return domain.Partida{}, &ErrCuentaNoExiste{Codigo: m.Cuenta}
		}

		movimientos = append(movimientos, m)
	}

	partida, err := domain.NewPartida(cliente, proveedor, descripcion, documento, movimientos)
	if err != nil {
		return domain.Partida{}, err
	}

	id, err := s.repo.Guardar(partida)
	if err != nil {
		return domain.Partida{}, err
	}
	partida.ID = id
	return partida, nil
}

func (s *Service) ListarResumen() ([]domain.PartidaResumen, error) {
	return s.repo.ListarResumen()
}

func (s *Service) ObtenerMovimientos(partidaID int) ([]domain.Movimiento, error) {
	return s.repo.ObtenerMovimientos(partidaID)
}

// ObtenerParaEditar devuelve la partida completa (con movimientos) para
// precargar el formulario de edición.
func (s *Service) ObtenerParaEditar(id int) (domain.Partida, error) {
	return s.repo.BuscarPorID(id)
}

// ActualizarPartida revalida TODAS las reglas de negocio (igual que al crear:
// partida doble, debe/haber exclusivo, cuentas existentes) antes de reemplazar
// la partida y sus movimientos. No se permite "guardar a medias" una edición
// que deje la partida descuadrada.
func (s *Service) ActualizarPartida(id int, cliente, proveedor int, descripcion, documento string, entradas []MovimientoEntrada) error {
	movimientos := make([]domain.Movimiento, 0, len(entradas))

	for _, entrada := range entradas {
		m, err := domain.NewMovimiento(entrada.Cuenta, entrada.Descripcion, entrada.Debe, entrada.Haber)
		if err != nil {
			return err
		}

		existe, err := s.cuentaValidator.Existe(m.Cuenta)
		if err != nil {
			return err
		}
		if !existe {
			return &ErrCuentaNoExiste{Codigo: m.Cuenta}
		}

		movimientos = append(movimientos, m)
	}

	partida, err := domain.NewPartida(cliente, proveedor, descripcion, documento, movimientos)
	if err != nil {
		return err
	}
	partida.ID = id

	return s.repo.Actualizar(partida)
}

// Eliminar borra la partida y sus movimientos.
func (s *Service) Eliminar(id int) error {
	return s.repo.Eliminar(id)
}

// esErrorDeValidacion es una utilidad para que el adaptador HTTP pueda
// identificar errores de negocio (a diferencia de errores de infraestructura)
// sin importar los tipos concretos del paquete domain.
func esErrorDeValidacion(err error) bool {
	var errCuenta *ErrCuentaNoExiste
	return errors.Is(err, domain.ErrCuentaRequerida) ||
		errors.Is(err, domain.ErrDebeHaberExclusivo) ||
		errors.Is(err, domain.ErrMontoNegativo) ||
		errors.Is(err, domain.ErrMovimientosInsuficientes) ||
		errors.Is(err, domain.ErrPartidaNoCuadra) ||
		errors.As(err, &errCuenta)
}

// EsErrorDeValidacion expone la utilidad para que el adaptador HTTP la use.
func EsErrorDeValidacion(err error) bool {
	return esErrorDeValidacion(err)
}

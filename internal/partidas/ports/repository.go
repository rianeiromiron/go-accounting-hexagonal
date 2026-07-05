package ports

import "contabilidad/internal/partidas/domain"

// Repository define lo que el dominio necesita para persistir partidas
// (junto con sus movimientos, como una sola unidad transaccional) y consultarlas.
type Repository interface {
	// Guardar inserta la partida y todos sus movimientos en una sola transacción.
	Guardar(p domain.Partida) (int, error)

	// ListarResumen devuelve la vista de consulta (join con clientes/proveedores).
	ListarResumen() ([]domain.PartidaResumen, error)

	// ObtenerMovimientos devuelve los movimientos de una partida específica.
	ObtenerMovimientos(partidaID int) ([]domain.Movimiento, error)

	// BuscarPorID devuelve la partida completa (con sus movimientos) para edición.
	BuscarPorID(id int) (domain.Partida, error)

	// Actualizar reemplaza los datos de la partida y TODOS sus movimientos
	// (borra los anteriores e inserta los nuevos) en una sola transacción.
	Actualizar(p domain.Partida) error

	// Eliminar borra la partida y todos sus movimientos asociados.
	Eliminar(id int) error
}

// CuentaValidator es un puerto que permite validar que un código de cuenta
// exista en el catálogo de cuentas, sin que el módulo de partidas dependa
// directamente del módulo de cuentas. Cualquier tipo que implemente
// Existe(codigo string) (bool, error) sirve - por ejemplo, el mismo
// repositorio MySQL que ya usa el módulo de cuentas cumple esta interfaz
// sin necesidad de escribir código adicional.
type CuentaValidator interface {
	Existe(codigo string) (bool, error)
}

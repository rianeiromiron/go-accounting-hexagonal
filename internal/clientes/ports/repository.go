package ports

import "contabilidad/internal/clientes/domain"

// Repository define lo que el dominio necesita para persistir clientes.
// No menciona MySQL ni ninguna tecnología concreta.
type Repository interface {
	Guardar(c domain.Cliente) (int, error)
	Listar() ([]domain.Cliente, error)
	BuscarPorID(id int) (domain.Cliente, error)
	Actualizar(c domain.Cliente) error
	Eliminar(id int) error

	// ExistePorNIT indica si ya existe un cliente con ese NIT.
	// excludeID permite excluir un registro de la búsqueda (útil al editar,
	// para no marcar como duplicado el propio cliente que se está actualizando).
	// Usa excludeID = 0 cuando no se necesita excluir nada (creación).
	ExistePorNIT(nit string, excludeID int) (bool, error)
}

// UsoEnPartidas es un puerto que permite verificar si un cliente tiene
// partidas asociadas, sin que el módulo de clientes dependa directamente
// del módulo de partidas. El repositorio MySQL de partidas ya implementa
// esta interfaz (método ExisteParaCliente) sin necesidad de código adicional.
type UsoEnPartidas interface {
	ExisteParaCliente(clienteID int) (bool, error)
}

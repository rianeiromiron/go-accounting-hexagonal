package ports

import "contabilidad/internal/proveedores/domain"

// Repository define lo que el dominio necesita para persistir proveedores.
type Repository interface {
	Guardar(p domain.Proveedor) (int, error)
	Listar() ([]domain.Proveedor, error)
	BuscarPorID(id int) (domain.Proveedor, error)
	Actualizar(p domain.Proveedor) error
	Eliminar(id int) error

	// ExistePorNIT indica si ya existe un proveedor con ese NIT.
	// excludeID = 0 cuando no se necesita excluir nada (creación).
	ExistePorNIT(nit string, excludeID int) (bool, error)
}

// UsoEnPartidas es un puerto que permite verificar si un proveedor tiene
// partidas asociadas, sin que el módulo de proveedores dependa directamente
// del módulo de partidas. El repositorio MySQL de partidas ya implementa
// esta interfaz (método ExisteParaProveedor) sin necesidad de código adicional.
type UsoEnPartidas interface {
	ExisteParaProveedor(proveedorID int) (bool, error)
}

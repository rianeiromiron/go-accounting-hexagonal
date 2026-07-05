package ports

import "contabilidad/internal/cuentas/domain"

// Repository define lo que el dominio necesita para persistir cuentas.
// No sabe nada de MySQL, SQL, ni de ninguna tecnología concreta.
// Cualquier adaptador (MySQL, Postgres, memoria para tests) puede implementarla.
type Repository interface {
	Existe(codigo string) (bool, error)
	Guardar(c domain.Cuenta) error
	Listar() ([]domain.Cuenta, error)
	ActualizarDescripcion(codigo, nuevaDescripcion string) error
	Eliminar(codigo string) error
}

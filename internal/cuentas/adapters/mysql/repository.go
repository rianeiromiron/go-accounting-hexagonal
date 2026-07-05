package mysql

import (
	"database/sql"

	"contabilidad/internal/cuentas/domain"
)

// Repository implementa ports.Repository usando MySQL.
// Esta es la misma lógica de acceso a datos que ya tenías en cuentas.go,
// solo movida a un adaptador que cumple la interfaz del puerto.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Existe(codigo string) (bool, error) {
	var encontrado string
	err := r.db.QueryRow("SELECT codigo FROM cuentas WHERE codigo = ?", codigo).Scan(&encontrado)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *Repository) Guardar(c domain.Cuenta) error {
	_, err := r.db.Exec(
		"INSERT INTO cuentas (codigo, descripcion, tipo) VALUES (?, ?, ?)",
		c.Codigo, c.Descripcion, c.Tipo,
	)
	return err
}

func (r *Repository) Listar() ([]domain.Cuenta, error) {
	rows, err := r.db.Query("SELECT codigo, descripcion, tipo FROM cuentas")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cuentas []domain.Cuenta
	for rows.Next() {
		var c domain.Cuenta
		if err := rows.Scan(&c.Codigo, &c.Descripcion, &c.Tipo); err != nil {
			return nil, err
		}
		cuentas = append(cuentas, c)
	}
	return cuentas, rows.Err()
}

func (r *Repository) ActualizarDescripcion(codigo, nuevaDescripcion string) error {
	_, err := r.db.Exec("UPDATE cuentas SET descripcion = ? WHERE codigo = ?", nuevaDescripcion, codigo)
	return err
}

func (r *Repository) Eliminar(codigo string) error {
	_, err := r.db.Exec("DELETE FROM cuentas WHERE codigo = ?", codigo)
	return err
}

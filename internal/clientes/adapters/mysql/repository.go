package mysql

import (
	"database/sql"

	"contabilidad/internal/clientes/domain"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Guardar(c domain.Cliente) (int, error) {
	result, err := r.db.Exec(
		"INSERT INTO clientes (nombre, nit, direccion, telefono, email) VALUES (?, ?, ?, ?, ?)",
		c.Nombre, c.NIT, c.Direccion, c.Telefono, c.Email,
	)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func (r *Repository) Listar() ([]domain.Cliente, error) {
	rows, err := r.db.Query("SELECT id, nombre, nit, direccion, telefono, email FROM clientes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clientes []domain.Cliente
	for rows.Next() {
		var c domain.Cliente
		if err := rows.Scan(&c.ID, &c.Nombre, &c.NIT, &c.Direccion, &c.Telefono, &c.Email); err != nil {
			return nil, err
		}
		clientes = append(clientes, c)
	}
	return clientes, rows.Err()
}

func (r *Repository) BuscarPorID(id int) (domain.Cliente, error) {
	var c domain.Cliente
	err := r.db.QueryRow(
		"SELECT id, nombre, nit, direccion, telefono, email FROM clientes WHERE id = ?", id,
	).Scan(&c.ID, &c.Nombre, &c.NIT, &c.Direccion, &c.Telefono, &c.Email)
	return c, err
}

func (r *Repository) Actualizar(c domain.Cliente) error {
	_, err := r.db.Exec(
		"UPDATE clientes SET nombre = ?, nit = ?, direccion = ?, telefono = ?, email = ? WHERE id = ?",
		c.Nombre, c.NIT, c.Direccion, c.Telefono, c.Email, c.ID,
	)
	return err
}

func (r *Repository) Eliminar(id int) error {
	_, err := r.db.Exec("DELETE FROM clientes WHERE id = ?", id)
	return err
}

func (r *Repository) ExistePorNIT(nit string, excludeID int) (bool, error) {
	var encontrado int
	err := r.db.QueryRow(
		"SELECT id FROM clientes WHERE nit = ? AND id != ? LIMIT 1", nit, excludeID,
	).Scan(&encontrado)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

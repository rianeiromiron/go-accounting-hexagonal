package mysql

import (
	"database/sql"

	"contabilidad/internal/proveedores/domain"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Guardar(p domain.Proveedor) (int, error) {
	result, err := r.db.Exec(
		"INSERT INTO proveedores (nombre, nit, direccion, telefono, email) VALUES (?, ?, ?, ?, ?)",
		p.Nombre, p.NIT, p.Direccion, p.Telefono, p.Email,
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

func (r *Repository) Listar() ([]domain.Proveedor, error) {
	rows, err := r.db.Query("SELECT id, nombre, nit, direccion, telefono, email FROM proveedores")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var proveedores []domain.Proveedor
	for rows.Next() {
		var p domain.Proveedor
		if err := rows.Scan(&p.ID, &p.Nombre, &p.NIT, &p.Direccion, &p.Telefono, &p.Email); err != nil {
			return nil, err
		}
		proveedores = append(proveedores, p)
	}
	return proveedores, rows.Err()
}

func (r *Repository) BuscarPorID(id int) (domain.Proveedor, error) {
	var p domain.Proveedor
	err := r.db.QueryRow(
		"SELECT id, nombre, nit, direccion, telefono, email FROM proveedores WHERE id = ?", id,
	).Scan(&p.ID, &p.Nombre, &p.NIT, &p.Direccion, &p.Telefono, &p.Email)
	return p, err
}

func (r *Repository) Actualizar(p domain.Proveedor) error {
	_, err := r.db.Exec(
		"UPDATE proveedores SET nombre = ?, nit = ?, direccion = ?, telefono = ?, email = ? WHERE id = ?",
		p.Nombre, p.NIT, p.Direccion, p.Telefono, p.Email, p.ID,
	)
	return err
}

func (r *Repository) Eliminar(id int) error {
	_, err := r.db.Exec("DELETE FROM proveedores WHERE id = ?", id)
	return err
}

func (r *Repository) ExistePorNIT(nit string, excludeID int) (bool, error) {
	var encontrado int
	err := r.db.QueryRow(
		"SELECT id FROM proveedores WHERE nit = ? AND id != ? LIMIT 1", nit, excludeID,
	).Scan(&encontrado)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

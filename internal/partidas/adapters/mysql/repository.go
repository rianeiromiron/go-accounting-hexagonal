package mysql

import (
	"database/sql"

	"contabilidad/internal/partidas/domain"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Guardar inserta la partida y todos sus movimientos en una sola transacción:
// si falla la inserción de cualquier movimiento, se revierte todo (incluida
// la partida), para nunca dejar una partida a medias sin sus movimientos.
func (r *Repository) Guardar(p domain.Partida) (int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}

	result, err := tx.Exec(
		"INSERT INTO partidas (cliente, proveedor, descripcion, documento) VALUES (?, ?, ?, ?)",
		p.Cliente, p.Proveedor, p.Descripcion, p.Documento,
	)
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	newID, err := result.LastInsertId()
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	for _, m := range p.Movimientos {
		_, err := tx.Exec(
			"INSERT INTO movimientos (partida_id, cuenta, descripcion, debe, haber) VALUES (?, ?, ?, ?, ?)",
			newID, m.Cuenta, m.Descripcion, m.Debe, m.Haber,
		)
		if err != nil {
			tx.Rollback()
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(newID), nil
}

// ListarResumen replica la consulta original: el mismo JOIN con clientes
// y proveedores, mostrando cuál de los dos aplica (o ninguno) por partida.
func (r *Repository) ListarResumen() ([]domain.PartidaResumen, error) {
	rows, err := r.db.Query(`SELECT 
			p.id,
			COALESCE(
				(CASE WHEN p.cliente > 0 THEN CONCAT('Cliente: ', c.nombre) END),
				(CASE WHEN p.proveedor > 0 THEN CONCAT('Proveedor: ', pr.nombre) END),
				'Sin Cliente/Proveedor'
			),
			p.descripcion,
			p.documento
		FROM partidas p
		LEFT JOIN clientes c ON p.cliente = c.id
		LEFT JOIN proveedores pr ON p.proveedor = pr.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []domain.PartidaResumen
	for rows.Next() {
		var pr domain.PartidaResumen
		if err := rows.Scan(&pr.ID, &pr.ClienteProveedor, &pr.Descripcion, &pr.Documento); err != nil {
			return nil, err
		}
		lista = append(lista, pr)
	}
	return lista, rows.Err()
}

func (r *Repository) ObtenerMovimientos(partidaID int) ([]domain.Movimiento, error) {
	rows, err := r.db.Query(
		"SELECT cuenta, descripcion, debe, haber FROM movimientos WHERE partida_id = ?", partidaID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []domain.Movimiento
	for rows.Next() {
		var m domain.Movimiento
		if err := rows.Scan(&m.Cuenta, &m.Descripcion, &m.Debe, &m.Haber); err != nil {
			return nil, err
		}
		lista = append(lista, m)
	}
	return lista, rows.Err()
}

// BuscarPorID devuelve la partida completa (encabezado + movimientos) para edición.
func (r *Repository) BuscarPorID(id int) (domain.Partida, error) {
	var p domain.Partida
	err := r.db.QueryRow(
		"SELECT id, cliente, proveedor, descripcion, documento FROM partidas WHERE id = ?", id,
	).Scan(&p.ID, &p.Cliente, &p.Proveedor, &p.Descripcion, &p.Documento)
	if err != nil {
		return domain.Partida{}, err
	}

	movimientos, err := r.ObtenerMovimientos(id)
	if err != nil {
		return domain.Partida{}, err
	}
	p.Movimientos = movimientos
	return p, nil
}

// Actualizar reemplaza el encabezado y TODOS los movimientos de la partida
// en una sola transacción: actualiza la fila de la partida, borra los
// movimientos anteriores, e inserta los nuevos. Si algo falla a mitad de
// camino, se revierte todo (nunca queda la partida sin sus movimientos).
func (r *Repository) Actualizar(p domain.Partida) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		"UPDATE partidas SET cliente = ?, proveedor = ?, descripcion = ?, documento = ? WHERE id = ?",
		p.Cliente, p.Proveedor, p.Descripcion, p.Documento, p.ID,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	if _, err := tx.Exec("DELETE FROM movimientos WHERE partida_id = ?", p.ID); err != nil {
		tx.Rollback()
		return err
	}

	for _, m := range p.Movimientos {
		_, err := tx.Exec(
			"INSERT INTO movimientos (partida_id, cuenta, descripcion, debe, haber) VALUES (?, ?, ?, ?, ?)",
			p.ID, m.Cuenta, m.Descripcion, m.Debe, m.Haber,
		)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

// Eliminar borra la partida y sus movimientos en una sola transacción
// (los movimientos primero, por la relación de dependencia).
func (r *Repository) Eliminar(id int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	if _, err := tx.Exec("DELETE FROM movimientos WHERE partida_id = ?", id); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec("DELETE FROM partidas WHERE id = ?", id); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// ExisteParaCliente indica si existe al menos una partida asociada a este cliente.
// Este método permite que el repositorio de partidas cumpla la interfaz
// ports.UsoEnPartidas del módulo de clientes, sin código adicional.
func (r *Repository) ExisteParaCliente(clienteID int) (bool, error) {
	var encontrado int
	err := r.db.QueryRow("SELECT id FROM partidas WHERE cliente = ? LIMIT 1", clienteID).Scan(&encontrado)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// ExisteParaProveedor indica si existe al menos una partida asociada a este proveedor.
// Cumple la interfaz ports.UsoEnPartidas del módulo de proveedores.
func (r *Repository) ExisteParaProveedor(proveedorID int) (bool, error) {
	var encontrado int
	err := r.db.QueryRow("SELECT id FROM partidas WHERE proveedor = ? LIMIT 1", proveedorID).Scan(&encontrado)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

package partidas

import (
	"errors"
	"testing"

	"contabilidad/internal/partidas/domain"
)

var errNoEncontrada = errors.New("partida no encontrada")

type repositorioFalso struct {
	partidas    map[int]domain.Partida
	nextID      int
	movimientos map[int][]domain.Movimiento
}

func nuevoRepositorioFalso() *repositorioFalso {
	return &repositorioFalso{
		partidas:    make(map[int]domain.Partida),
		movimientos: make(map[int][]domain.Movimiento),
		nextID:      1,
	}
}

func (r *repositorioFalso) Guardar(p domain.Partida) (int, error) {
	p.ID = r.nextID
	r.partidas[p.ID] = p
	r.movimientos[p.ID] = p.Movimientos
	r.nextID++
	return p.ID, nil
}

func (r *repositorioFalso) ListarResumen() ([]domain.PartidaResumen, error) {
	var lista []domain.PartidaResumen
	for _, p := range r.partidas {
		lista = append(lista, domain.PartidaResumen{
			ID:          p.ID,
			Descripcion: p.Descripcion,
			Documento:   p.Documento,
		})
	}
	return lista, nil
}

func (r *repositorioFalso) ObtenerMovimientos(partidaID int) ([]domain.Movimiento, error) {
	return r.movimientos[partidaID], nil
}

func (r *repositorioFalso) BuscarPorID(id int) (domain.Partida, error) {
	p, ok := r.partidas[id]
	if !ok {
		return domain.Partida{}, errNoEncontrada
	}
	p.Movimientos = r.movimientos[id]
	return p, nil
}

func (r *repositorioFalso) Actualizar(p domain.Partida) error {
	if _, ok := r.partidas[p.ID]; !ok {
		return errNoEncontrada
	}
	r.partidas[p.ID] = p
	r.movimientos[p.ID] = p.Movimientos
	return nil
}

func (r *repositorioFalso) Eliminar(id int) error {
	delete(r.partidas, id)
	delete(r.movimientos, id)
	return nil
}

// cuentaValidatorFalso simula el catálogo de cuentas sin usar MySQL.
type cuentaValidatorFalso struct {
	cuentasExistentes map[string]bool
}

func (c *cuentaValidatorFalso) Existe(codigo string) (bool, error) {
	return c.cuentasExistentes[codigo], nil
}

func TestCrearPartida_Exitosa(t *testing.T) {
	repo := nuevoRepositorioFalso()
	validador := &cuentaValidatorFalso{cuentasExistentes: map[string]bool{"101": true, "201": true}}
	service := NewService(repo, validador)

	entradas := []MovimientoEntrada{
		{Cuenta: "101", Descripcion: "Caja", Debe: 100.0, Haber: 0},
		{Cuenta: "201", Descripcion: "Proveedores", Debe: 0, Haber: 100.0},
	}

	p, err := service.CrearPartida(0, 0, "Compra", "FAC-001", entradas)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if p.ID == 0 {
		t.Fatal("se esperaba que el repositorio asignara un ID")
	}
}

func TestCrearPartida_CuentaNoExiste(t *testing.T) {
	repo := nuevoRepositorioFalso()
	validador := &cuentaValidatorFalso{cuentasExistentes: map[string]bool{"101": true}}
	service := NewService(repo, validador)

	entradas := []MovimientoEntrada{
		{Cuenta: "101", Descripcion: "Caja", Debe: 100.0, Haber: 0},
		{Cuenta: "999", Descripcion: "Cuenta inventada", Debe: 0, Haber: 100.0},
	}

	_, err := service.CrearPartida(0, 0, "Compra", "FAC-001", entradas)
	if err == nil {
		t.Fatal("se esperaba un error porque la cuenta 999 no existe")
	}
	if !EsErrorDeValidacion(err) {
		t.Fatalf("se esperaba que fuera un error de validación, se obtuvo: %v", err)
	}
}

func TestCrearPartida_NoCuadraSePropaga(t *testing.T) {
	repo := nuevoRepositorioFalso()
	validador := &cuentaValidatorFalso{cuentasExistentes: map[string]bool{"101": true, "201": true}}
	service := NewService(repo, validador)

	entradas := []MovimientoEntrada{
		{Cuenta: "101", Descripcion: "Caja", Debe: 100.0, Haber: 0},
		{Cuenta: "201", Descripcion: "Proveedores", Debe: 0, Haber: 50.0},
	}

	_, err := service.CrearPartida(0, 0, "Compra", "FAC-001", entradas)
	if err != domain.ErrPartidaNoCuadra {
		t.Fatalf("se esperaba ErrPartidaNoCuadra, se obtuvo: %v", err)
	}
}

func TestCrearPartida_ValidaLaCuentaAntesQueElCuadre(t *testing.T) {
	// Si la cuenta de una línea no existe, ni siquiera debe llegar a
	// verificar si la partida cuadra: se corta en la primera línea inválida.
	repo := nuevoRepositorioFalso()
	validador := &cuentaValidatorFalso{cuentasExistentes: map[string]bool{}}
	service := NewService(repo, validador)

	entradas := []MovimientoEntrada{
		{Cuenta: "999", Descripcion: "No existe", Debe: 100.0, Haber: 0},
	}

	_, err := service.CrearPartida(0, 0, "Compra", "FAC-001", entradas)
	if err == nil {
		t.Fatal("se esperaba un error")
	}
}

func TestCrearPartida_ClienteYProveedorSimultaneos(t *testing.T) {
	repo := nuevoRepositorioFalso()
	validador := &cuentaValidatorFalso{cuentasExistentes: map[string]bool{"101": true, "201": true}}
	service := NewService(repo, validador)

	entradas := []MovimientoEntrada{
		{Cuenta: "101", Descripcion: "Caja", Debe: 50.0, Haber: 0},
		{Cuenta: "201", Descripcion: "Proveedores", Debe: 0, Haber: 50.0},
	}

	p, err := service.CrearPartida(3, 8, "Compra mixta", "FAC-002", entradas)
	if err != nil {
		t.Fatalf("cliente y proveedor simultáneos deben ser permitidos: %v", err)
	}
	if p.Cliente != 3 || p.Proveedor != 8 {
		t.Fatalf("cliente/proveedor no se preservaron: %+v", p)
	}
}

func TestActualizarPartida_Exitosa(t *testing.T) {
	repo := nuevoRepositorioFalso()
	validador := &cuentaValidatorFalso{cuentasExistentes: map[string]bool{"101": true, "201": true}}
	service := NewService(repo, validador)

	p, _ := service.CrearPartida(0, 0, "Original", "FAC-001", []MovimientoEntrada{
		{Cuenta: "101", Descripcion: "Caja", Debe: 100.0, Haber: 0},
		{Cuenta: "201", Descripcion: "Proveedores", Debe: 0, Haber: 100.0},
	})

	err := service.ActualizarPartida(p.ID, 0, 0, "Modificada", "FAC-001-B", []MovimientoEntrada{
		{Cuenta: "101", Descripcion: "Caja", Debe: 200.0, Haber: 0},
		{Cuenta: "201", Descripcion: "Proveedores", Debe: 0, Haber: 200.0},
	})
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}

	actualizada, err := service.ObtenerParaEditar(p.ID)
	if err != nil {
		t.Fatalf("no se esperaba error al recuperar: %v", err)
	}
	if actualizada.Descripcion != "Modificada" {
		t.Fatalf("se esperaba descripción 'Modificada', se obtuvo %q", actualizada.Descripcion)
	}
	if len(actualizada.Movimientos) != 2 || actualizada.Movimientos[0].Debe != 200.0 {
		t.Fatalf("los movimientos no se reemplazaron correctamente: %+v", actualizada.Movimientos)
	}
}

func TestActualizarPartida_RechazaSiNoCuadra(t *testing.T) {
	repo := nuevoRepositorioFalso()
	validador := &cuentaValidatorFalso{cuentasExistentes: map[string]bool{"101": true, "201": true}}
	service := NewService(repo, validador)

	p, _ := service.CrearPartida(0, 0, "Original", "FAC-001", []MovimientoEntrada{
		{Cuenta: "101", Descripcion: "Caja", Debe: 100.0, Haber: 0},
		{Cuenta: "201", Descripcion: "Proveedores", Debe: 0, Haber: 100.0},
	})

	err := service.ActualizarPartida(p.ID, 0, 0, "Modificada", "FAC-001", []MovimientoEntrada{
		{Cuenta: "101", Descripcion: "Caja", Debe: 100.0, Haber: 0},
		{Cuenta: "201", Descripcion: "Proveedores", Debe: 0, Haber: 50.0},
	})
	if err != domain.ErrPartidaNoCuadra {
		t.Fatalf("se esperaba ErrPartidaNoCuadra, se obtuvo: %v", err)
	}

	// La partida original NO debe haberse modificado tras el intento fallido.
	original, _ := service.ObtenerParaEditar(p.ID)
	if original.Descripcion != "Original" {
		t.Fatalf("la partida no debía modificarse tras una actualización inválida, quedó: %+v", original)
	}
}

func TestEliminarPartida(t *testing.T) {
	repo := nuevoRepositorioFalso()
	validador := &cuentaValidatorFalso{cuentasExistentes: map[string]bool{"101": true, "201": true}}
	service := NewService(repo, validador)

	p, _ := service.CrearPartida(0, 0, "A eliminar", "FAC-009", []MovimientoEntrada{
		{Cuenta: "101", Descripcion: "Caja", Debe: 10.0, Haber: 0},
		{Cuenta: "201", Descripcion: "Proveedores", Debe: 0, Haber: 10.0},
	})

	if err := service.Eliminar(p.ID); err != nil {
		t.Fatalf("no se esperaba error al eliminar: %v", err)
	}

	if _, err := service.ObtenerParaEditar(p.ID); err == nil {
		t.Fatal("se esperaba error al buscar una partida ya eliminada")
	}
}

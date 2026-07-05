package httpapi

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"

	"contabilidad/internal/clientes"
	"contabilidad/internal/clientes/domain"
)

type Handler struct {
	service *clientes.Service
}

func NewHandler(service *clientes.Service) *Handler {
	return &Handler{service: service}
}

// mapValidationError traduce un error de dominio a un mensaje HTTP claro.
// Devuelve (mensaje, true) si es un error de validación conocido,
// o ("", false) si es un error de infraestructura (ej. falla de MySQL).
func mapValidationError(err error) (string, bool) {
	switch {
	case errors.Is(err, domain.ErrNombreRequerido),
		errors.Is(err, domain.ErrNITRequerido),
		errors.Is(err, domain.ErrNITInvalido),
		errors.Is(err, domain.ErrEmailInvalido),
		errors.Is(err, domain.ErrTelefonoInvalido),
		errors.Is(err, clientes.ErrNITDuplicado),
		errors.Is(err, clientes.ErrClienteEnUso):
		return err.Error(), true
	default:
		return "", false
	}
}

func (h *Handler) Listar(w http.ResponseWriter, r *http.Request) {
	lista, err := h.service.Listar()
	if err != nil {
		http.Error(w, "Error al consultar clientes", http.StatusInternalServerError)
		return
	}
	tmpl := template.Must(template.ParseFiles("clientes/templates/clientes.html"))
	tmpl.Execute(w, lista)
}

func (h *Handler) Nuevo(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("clientes/templates/nuevo_cliente.html"))
	tmpl.Execute(w, nil)
}

func (h *Handler) Guardar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	_, err := h.service.CrearCliente(
		r.FormValue("nombre"),
		r.FormValue("nit"),
		r.FormValue("direccion"),
		r.FormValue("telefono"),
		r.FormValue("email"),
	)
	if err != nil {
		if msg, esValidacion := mapValidationError(err); esValidacion {
			http.Error(w, msg, http.StatusBadRequest)
			return
		}
		http.Error(w, "Error al guardar el cliente", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/clientes", http.StatusSeeOther)
}

func (h *Handler) Editar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	cliente, err := h.service.ObtenerParaEditar(id)
	if err != nil {
		http.Error(w, "Cliente no encontrado", http.StatusNotFound)
		return
	}

	tmpl := template.Must(template.ParseFiles("clientes/templates/editar_cliente.html"))
	tmpl.Execute(w, cliente)
}

func (h *Handler) Actualizar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	err = h.service.ActualizarCliente(
		id,
		r.FormValue("nombre"),
		r.FormValue("nit"),
		r.FormValue("direccion"),
		r.FormValue("telefono"),
		r.FormValue("email"),
	)
	if err != nil {
		if msg, esValidacion := mapValidationError(err); esValidacion {
			http.Error(w, msg, http.StatusBadRequest)
			return
		}
		http.Error(w, "Error al actualizar el cliente", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/clientes", http.StatusSeeOther)
}

func (h *Handler) Eliminar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	if err := h.service.Eliminar(id); err != nil {
		if msg, esValidacion := mapValidationError(err); esValidacion {
			http.Error(w, msg, http.StatusBadRequest)
			return
		}
		http.Error(w, "Error al eliminar el cliente", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/clientes", http.StatusSeeOther)
}

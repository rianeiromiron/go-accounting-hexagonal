package httpapi

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"

	"contabilidad/internal/proveedores"
	"contabilidad/internal/proveedores/domain"
)

type Handler struct {
	service *proveedores.Service
}

func NewHandler(service *proveedores.Service) *Handler {
	return &Handler{service: service}
}

func mapValidationError(err error) (string, bool) {
	switch {
	case errors.Is(err, domain.ErrNombreRequerido),
		errors.Is(err, domain.ErrNITRequerido),
		errors.Is(err, domain.ErrNITInvalido),
		errors.Is(err, domain.ErrEmailInvalido),
		errors.Is(err, domain.ErrTelefonoInvalido),
		errors.Is(err, proveedores.ErrNITDuplicado),
		errors.Is(err, proveedores.ErrProveedorEnUso):
		return err.Error(), true
	default:
		return "", false
	}
}

func (h *Handler) Listar(w http.ResponseWriter, r *http.Request) {
	lista, err := h.service.Listar()
	if err != nil {
		http.Error(w, "Error al consultar proveedores", http.StatusInternalServerError)
		return
	}
	tmpl := template.Must(template.ParseFiles("proveedores/templates/proveedores.html"))
	tmpl.Execute(w, lista)
}

func (h *Handler) Nuevo(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("proveedores/templates/nuevo_proveedor.html"))
	tmpl.Execute(w, nil)
}

func (h *Handler) Guardar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	_, err := h.service.CrearProveedor(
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
		http.Error(w, "Error al guardar el proveedor", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/proveedores", http.StatusSeeOther)
}

func (h *Handler) Editar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	proveedor, err := h.service.ObtenerParaEditar(id)
	if err != nil {
		http.Error(w, "Proveedor no encontrado", http.StatusNotFound)
		return
	}

	tmpl := template.Must(template.ParseFiles("proveedores/templates/editar_proveedor.html"))
	tmpl.Execute(w, proveedor)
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

	err = h.service.ActualizarProveedor(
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
		http.Error(w, "Error al actualizar el proveedor", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/proveedores", http.StatusSeeOther)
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
		http.Error(w, "Error al eliminar el proveedor", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/proveedores", http.StatusSeeOther)
}

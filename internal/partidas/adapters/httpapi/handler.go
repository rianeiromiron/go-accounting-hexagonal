package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"contabilidad/internal/partidas"
)

type Handler struct {
	service *partidas.Service
}

func NewHandler(service *partidas.Service) *Handler {
	return &Handler{service: service}
}

// Crear procesa el formulario de nueva partida. Mantiene los mismos nombres
// de campos del formulario original (cuenta[], descripcion[], debe[], haber[]).
func (h *Handler) Crear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error al procesar el formulario", http.StatusBadRequest)
		return
	}

	clienteID, _ := strconv.Atoi(r.FormValue("cliente"))
	proveedorID, _ := strconv.Atoi(r.FormValue("proveedor"))
	descripcion := r.FormValue("descripcion")
	documento := r.FormValue("documento")

	cuentasForm := r.Form["cuenta[]"]
	descripcionesForm := r.Form["descripcion[]"]
	debesForm := r.Form["debe[]"]
	habersForm := r.Form["haber[]"]

	entradas := make([]partidas.MovimientoEntrada, 0, len(cuentasForm))
	for i := range cuentasForm {
		var debe, haber float64

		if i < len(debesForm) && strings.TrimSpace(debesForm[i]) != "" {
			d, err := strconv.ParseFloat(debesForm[i], 64)
			if err != nil {
				http.Error(w, "El valor de 'debe' en la línea "+strconv.Itoa(i+1)+" no es un número válido", http.StatusBadRequest)
				return
			}
			debe = d
		}
		if i < len(habersForm) && strings.TrimSpace(habersForm[i]) != "" {
			hb, err := strconv.ParseFloat(habersForm[i], 64)
			if err != nil {
				http.Error(w, "El valor de 'haber' en la línea "+strconv.Itoa(i+1)+" no es un número válido", http.StatusBadRequest)
				return
			}
			haber = hb
		}

		desc := ""
		if i < len(descripcionesForm) {
			desc = descripcionesForm[i]
		}

		entradas = append(entradas, partidas.MovimientoEntrada{
			Cuenta:      cuentasForm[i],
			Descripcion: desc,
			Debe:        debe,
			Haber:       haber,
		})
	}

	_, err := h.service.CrearPartida(clienteID, proveedorID, descripcion, documento, entradas)
	if err != nil {
		if partidas.EsErrorDeValidacion(err) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "Error al crear la partida", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/partidas", http.StatusSeeOther)
}

// ConsultarResumen devuelve el JSON que consume partidaconsulta.html,
// con las mismas claves (ID, ClienteProveedor, Descripcion, Documento).
func (h *Handler) ConsultarResumen(w http.ResponseWriter, r *http.Request) {
	lista, err := h.service.ListarResumen()
	if err != nil {
		http.Error(w, "Error al consultar las partidas", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lista)
}

// ObtenerMovimientos devuelve el JSON que consume el detalle de movimientos
// (mismas claves: Cuenta, Descripcion, Debe, Haber).
func (h *Handler) ObtenerMovimientos(w http.ResponseWriter, r *http.Request) {
	partidaIDStr := strings.TrimPrefix(r.URL.Path, "/obtener-movimientos/")
	if partidaIDStr == "" {
		http.Error(w, "ID de partida no proporcionado", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(partidaIDStr)
	if err != nil {
		http.Error(w, "ID de partida inválido", http.StatusBadRequest)
		return
	}

	movimientos, err := h.service.ObtenerMovimientos(id)
	if err != nil {
		http.Error(w, "Error al consultar los movimientos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movimientos)
}

// ObtenerDetalle devuelve el JSON completo de una partida (encabezado +
// movimientos) para precargar el formulario de edición.
func (h *Handler) ObtenerDetalle(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/obtener-partida/")
	if idStr == "" {
		http.Error(w, "ID de partida no proporcionado", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID de partida inválido", http.StatusBadRequest)
		return
	}

	partida, err := h.service.ObtenerParaEditar(id)
	if err != nil {
		http.Error(w, "Partida no encontrada", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(partida)
}

// Actualizar procesa el formulario de edición. Usa los mismos nombres de
// campos que Crear, más un campo "id" para identificar la partida a editar.
func (h *Handler) Actualizar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error al procesar el formulario", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "ID de partida inválido", http.StatusBadRequest)
		return
	}

	clienteID, _ := strconv.Atoi(r.FormValue("cliente"))
	proveedorID, _ := strconv.Atoi(r.FormValue("proveedor"))
	descripcion := r.FormValue("descripcion")
	documento := r.FormValue("documento")

	cuentasForm := r.Form["cuenta[]"]
	descripcionesForm := r.Form["descripcion[]"]
	debesForm := r.Form["debe[]"]
	habersForm := r.Form["haber[]"]

	entradas := make([]partidas.MovimientoEntrada, 0, len(cuentasForm))
	for i := range cuentasForm {
		var debe, haber float64

		if i < len(debesForm) && strings.TrimSpace(debesForm[i]) != "" {
			d, err := strconv.ParseFloat(debesForm[i], 64)
			if err != nil {
				http.Error(w, "El valor de 'debe' en la línea "+strconv.Itoa(i+1)+" no es un número válido", http.StatusBadRequest)
				return
			}
			debe = d
		}
		if i < len(habersForm) && strings.TrimSpace(habersForm[i]) != "" {
			hb, err := strconv.ParseFloat(habersForm[i], 64)
			if err != nil {
				http.Error(w, "El valor de 'haber' en la línea "+strconv.Itoa(i+1)+" no es un número válido", http.StatusBadRequest)
				return
			}
			haber = hb
		}

		desc := ""
		if i < len(descripcionesForm) {
			desc = descripcionesForm[i]
		}

		entradas = append(entradas, partidas.MovimientoEntrada{
			Cuenta:      cuentasForm[i],
			Descripcion: desc,
			Debe:        debe,
			Haber:       haber,
		})
	}

	err = h.service.ActualizarPartida(id, clienteID, proveedorID, descripcion, documento, entradas)
	if err != nil {
		if partidas.EsErrorDeValidacion(err) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "Error al actualizar la partida", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/partidas", http.StatusSeeOther)
}

// Eliminar borra una partida (y sus movimientos) a partir de un ID enviado
// como JSON, igual que el patrón ya usado en cuentas.
func (h *Handler) Eliminar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var request struct {
		ID int `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Error al decodificar la solicitud", http.StatusBadRequest)
		return
	}
	if err := h.service.Eliminar(request.ID); err != nil {
		http.Error(w, "Error al eliminar la partida", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

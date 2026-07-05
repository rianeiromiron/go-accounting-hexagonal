package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"

	"contabilidad/internal/cuentas"
	"contabilidad/internal/cuentas/domain"
)

// Handler conecta las rutas HTTP con el servicio de cuentas.
// No contiene reglas de negocio: solo lee el request, llama al servicio,
// y traduce el resultado (o el error) a una respuesta HTTP.
type Handler struct {
	service *cuentas.Service
}

func NewHandler(service *cuentas.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Insertar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error al procesar el formulario", http.StatusBadRequest)
		return
	}

	codigo := r.FormValue("numeroCuenta")
	descripcion := r.FormValue("descripcionCuenta")
	tipo := r.FormValue("tipoCuenta")

	_, err := h.service.CrearCuenta(codigo, descripcion, tipo)
	if err != nil {
		switch {
		case errors.Is(err, cuentas.ErrCuentaDuplicada):
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<script>alert("Ya existe una cuenta con ese código"); window.location.href="/cuentasing.html";</script>`)
		case errors.Is(err, domain.ErrCodigoInvalido),
			errors.Is(err, domain.ErrDescripcionRequerida),
			errors.Is(err, domain.ErrTipoRequerido):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			http.Error(w, "Error al insertar la cuenta", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/cuentasing.html", http.StatusSeeOther)
}

func (h *Handler) Consultar(w http.ResponseWriter, r *http.Request) {
	cuentasList, err := h.service.Listar()
	if err != nil {
		http.Error(w, "Error al consultar cuentas: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	t, err := template.New("cuentas").Parse(tablaCuentasTemplate)
	if err != nil {
		http.Error(w, "Error al generar la vista", http.StatusInternalServerError)
		return
	}
	t.Execute(w, cuentasList)
}

func (h *Handler) Editar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	codigo := r.FormValue("codigo")
	nuevaDescripcion := r.FormValue("descripcion")

	if err := h.service.ActualizarDescripcion(codigo, nuevaDescripcion); err != nil {
		http.Error(w, "Error al actualizar la cuenta", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) Eliminar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var request struct {
		Codigo string `json:"codigo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Error al decodificar la solicitud", http.StatusBadRequest)
		return
	}
	if err := h.service.Eliminar(request.Codigo); err != nil {
		http.Error(w, "Error al eliminar la cuenta", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// tablaCuentasTemplate es el mismo HTML que ya tenías en cuentas.go (ConsultaCuenta):
// buscador, columna de Acciones con botones Editar/Eliminar, formulario de edición
// inline, y el JavaScript que llama a /editarCuenta y /eliminarCuenta.
const tablaCuentasTemplate = `
<!DOCTYPE html>
<html lang="es">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>Visualización de Cuentas</title>
	<style>
		table {
			width: 100%;
			border-collapse: collapse;
			margin: 20px 0;
			font-family: 'Arial', sans-serif;
			font-size: 14px;
		}
		th, td {
			padding: 10px;
			border: 1px solid #ddd;
			text-align: left;
		}
		th {
			background-color: #f4f4f4;
		}
		tr:hover {
			background-color: #f9f9f9;
		}
		.search {
			margin-bottom: 20px;
		}
		.search input {
			padding: 5px;
			width: 300px;
		}
		.container {
			text-align: center;
			background-color: #fff;
			padding: 20px;
			border-radius: 10px;
			box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
			width: 400px;
		}
		.button {
			display: inline-block;
			padding: 5px 10px;
			margin: 2px;
			font-size: 14px;
			color: white;
			background-color: #007bff;
			border: none;
			border-radius: 5px;
			cursor: pointer;
			text-decoration: none;
		}
		.button.delete {
			background-color: #dc3545;
		}
		.button.edit {
			background-color: #28a745;
		}
	</style>
</head>
<body>
	<h1>Visualización de Cuentas</h1>
	<div class="search">
		<input type="text" id="searchInput" placeholder="Buscar por código o descripción...">
	</div>
	<table id="cuentasTable">
		<thead>
			<tr>
				<th>Código</th>
				<th>Descripción</th>
				<th>Tipo</th>
				<th>Acciones</th>
			</tr>
		</thead>
		<tbody>
			{{range .}}
			<tr>
				<td>{{.Codigo}}</td>
				<td>{{.Descripcion}}</td>
				<td>{{.Tipo}}</td>
				<td>
					<button class="button edit" onclick="editarCuenta('{{.Codigo}}')">Editar</button>
					<button class="button delete" onclick="eliminarCuenta('{{.Codigo}}')">Eliminar</button>
				</td>
			</tr>
			{{else}}
			<tr>
				<td colspan="4">No se encontraron cuentas</td>
			</tr>
			{{end}}
		</tbody>
	</table>

	<div id="editarForm" style="display: none;">
		<h2>Editar Descripción</h2>
		<form id="formEditar" onsubmit="guardarCambios(event)">
			<input type="hidden" id="codigoCuenta" name="codigo">
			<label for="nuevaDescripcion">Nueva Descripción:</label>
			<input type="text" id="nuevaDescripcion" name="descripcion" required>
			<button type="submit" class="button">Guardar</button>
			<button type="button" class="button delete" onclick="cancelarEdicion()">Cancelar</button>
		</form>
	</div>

	<button class="button" onclick="location.href='/cuentas'">Regresar</button>

	<script>
		document.getElementById('searchInput').addEventListener('input', function() {
			const filter = this.value.toLowerCase();
			const rows = document.querySelectorAll('#cuentasTable tbody tr');
			rows.forEach(row => {
				const codigo = row.cells[0].textContent.toLowerCase();
				const descripcion = row.cells[1].textContent.toLowerCase();
				if (codigo.includes(filter) || descripcion.includes(filter)) {
					row.style.display = '';
				} else {
					row.style.display = 'none';
				}
			});
		});

		function editarCuenta(codigo) {
			const filas = document.querySelectorAll('#cuentasTable tbody tr');
			filas.forEach(fila => {
				const codigoFila = fila.cells[0].textContent;
				if (codigoFila === codigo) {
					const descripcion = fila.cells[1].textContent;
					document.getElementById('codigoCuenta').value = codigo;
					document.getElementById('nuevaDescripcion').value = descripcion;
					document.getElementById('editarForm').style.display = 'block';
					return;
				}
			});
		}

		function cancelarEdicion() {
			document.getElementById('editarForm').style.display = 'none';
		}

		function guardarCambios(event) {
			event.preventDefault();
			const formData = new FormData(event.target);
			fetch('/editarCuenta', {
				method: 'POST',
				body: formData
			}).then(response => {
				if (response.ok) {
					location.reload();
				} else {
					alert('Error al guardar los cambios');
				}
			});
		}

		function eliminarCuenta(codigo) {
			if (confirm('¿Estás seguro de que deseas eliminar esta cuenta?')) {
				fetch('/eliminarCuenta', {
					method: 'POST',
					headers: {
						'Content-Type': 'application/json'
					},
					body: JSON.stringify({ codigo: codigo })
				}).then(response => {
					if (response.ok) {
						location.reload();
					} else {
						alert('Error al eliminar la cuenta');
					}
				});
			}
		}
	</script>
</body>
</html>
`

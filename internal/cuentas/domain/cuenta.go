package domain

import "errors"

// Cuenta representa una cuenta contable del catálogo (activo, pasivo, ingreso, etc.)
type Cuenta struct {
	Codigo      string
	Descripcion string
	Tipo        string
}

// Errores de validación del dominio. El código de infraestructura (HTTP, DB)
// traduce estos errores a lo que corresponda (mensaje HTTP, log, etc.),
// pero el dominio no sabe nada de eso.
var (
	ErrCodigoInvalido       = errors.New("el código de cuenta debe tener entre 1 y 20 caracteres")
	ErrDescripcionRequerida = errors.New("la descripción de la cuenta es obligatoria")
	ErrTipoRequerido        = errors.New("el tipo de cuenta es obligatorio")
)

// NewCuenta valida los datos y construye una Cuenta.
// Es la misma validación que tenías en procesaingresoCuenta/InsertarCuenta,
// solo que ahora vive en un solo lugar y se puede probar sin HTTP ni base de datos.
func NewCuenta(codigo, descripcion, tipo string) (Cuenta, error) {
	if len(codigo) == 0 || len(codigo) > 20 {
		return Cuenta{}, ErrCodigoInvalido
	}
	if descripcion == "" {
		return Cuenta{}, ErrDescripcionRequerida
	}
	if tipo == "" {
		return Cuenta{}, ErrTipoRequerido
	}

	// El código original solo usaba el primer carácter del tipo (string(PtipoCuenta[0]))
	return Cuenta{
		Codigo:      codigo,
		Descripcion: descripcion,
		Tipo:        string(tipo[0]),
	}, nil
}

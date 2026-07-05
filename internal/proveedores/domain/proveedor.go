package domain

import (
	"errors"
	"regexp"
	"strings"
)

// Proveedor representa un proveedor del sistema de contabilidad.
type Proveedor struct {
	ID        int
	Nombre    string
	NIT       string
	Direccion string
	Telefono  string
	Email     string
}

var (
	ErrNombreRequerido  = errors.New("el nombre del proveedor es obligatorio")
	ErrNITRequerido     = errors.New("el NIT es obligatorio")
	ErrNITInvalido      = errors.New("el NIT debe tener el formato NNNNNNN-D (dígitos, guión, y un dígito o 'K' verificador)")
	ErrEmailInvalido    = errors.New("el formato del email no es válido")
	ErrTelefonoInvalido = errors.New("el teléfono debe contener solo dígitos (8 a 15 dígitos)")
)

var nitRegex = regexp.MustCompile(`^[0-9]+-[0-9Kk]$`)
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
var telefonoRegex = regexp.MustCompile(`^[0-9]{8,15}$`)

// NewProveedor valida los datos y construye un Proveedor.
// Mismas reglas que Cliente: nombre y NIT obligatorios; dirección,
// teléfono y email opcionales, pero con formato válido si se proporcionan.
func NewProveedor(nombre, nit, direccion, telefono, email string) (Proveedor, error) {
	nombre = strings.TrimSpace(nombre)
	nit = strings.TrimSpace(nit)
	direccion = strings.TrimSpace(direccion)
	telefono = strings.TrimSpace(telefono)
	email = strings.TrimSpace(email)

	if nombre == "" {
		return Proveedor{}, ErrNombreRequerido
	}

	if nit == "" {
		return Proveedor{}, ErrNITRequerido
	}
	if !nitRegex.MatchString(nit) {
		return Proveedor{}, ErrNITInvalido
	}

	if email != "" && !emailRegex.MatchString(email) {
		return Proveedor{}, ErrEmailInvalido
	}

	if telefono != "" {
		telefonoLimpio := strings.NewReplacer(" ", "", "-", "", "+", "").Replace(telefono)
		if !telefonoRegex.MatchString(telefonoLimpio) {
			return Proveedor{}, ErrTelefonoInvalido
		}
		telefono = telefonoLimpio
	}

	return Proveedor{
		Nombre:    nombre,
		NIT:       nit,
		Direccion: direccion,
		Telefono:  telefono,
		Email:     email,
	}, nil
}

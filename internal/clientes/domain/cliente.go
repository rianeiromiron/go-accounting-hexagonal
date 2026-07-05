package domain

import (
	"errors"
	"regexp"
	"strings"
)

// Cliente representa un cliente del sistema de contabilidad.
type Cliente struct {
	ID        int
	Nombre    string
	NIT       string
	Direccion string
	Telefono  string
	Email     string
}

var (
	ErrNombreRequerido = errors.New("el nombre del cliente es obligatorio")
	ErrNITRequerido    = errors.New("el NIT es obligatorio")
	ErrNITInvalido     = errors.New("el NIT debe tener el formato NNNNNNN-D (dígitos, guión, y un dígito o 'K' verificador)")
	ErrEmailInvalido   = errors.New("el formato del email no es válido")
	ErrTelefonoInvalido = errors.New("el teléfono debe contener solo dígitos (8 a 15 dígitos)")
)

// nitRegex valida el formato guatemalteco: uno o más dígitos, guión,
// y un dígito verificador que puede ser 0-9 o K/k.
var nitRegex = regexp.MustCompile(`^[0-9]+-[0-9Kk]$`)

// emailRegex es una validación de formato razonable, no exhaustiva RFC 5322.
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// telefonoRegex acepta solo dígitos, entre 8 y 15 (para permitir código de país).
var telefonoRegex = regexp.MustCompile(`^[0-9]{8,15}$`)

// NewCliente valida los datos y construye un Cliente.
// Nombre y NIT son obligatorios. Dirección, teléfono y email son
// opcionales, pero si se proporcionan deben tener formato válido.
func NewCliente(nombre, nit, direccion, telefono, email string) (Cliente, error) {
	nombre = strings.TrimSpace(nombre)
	nit = strings.TrimSpace(nit)
	direccion = strings.TrimSpace(direccion)
	telefono = strings.TrimSpace(telefono)
	email = strings.TrimSpace(email)

	if nombre == "" {
		return Cliente{}, ErrNombreRequerido
	}

	if nit == "" {
		return Cliente{}, ErrNITRequerido
	}
	if !nitRegex.MatchString(nit) {
		return Cliente{}, ErrNITInvalido
	}

	if email != "" && !emailRegex.MatchString(email) {
		return Cliente{}, ErrEmailInvalido
	}

	if telefono != "" {
		telefonoLimpio := strings.NewReplacer(" ", "", "-", "", "+", "").Replace(telefono)
		if !telefonoRegex.MatchString(telefonoLimpio) {
			return Cliente{}, ErrTelefonoInvalido
		}
		telefono = telefonoLimpio
	}

	return Cliente{
		Nombre:    nombre,
		NIT:       nit,
		Direccion: direccion,
		Telefono:  telefono,
		Email:     email,
	}, nil
}

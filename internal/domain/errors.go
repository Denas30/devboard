package domain

import "errors"

var (
	//ErrNotFound reutilizable
	ErrNotFound = errors.New("recurso no encontrado")
	//ErrAlreadyExists reutilizable
	ErrAlreadyExists = errors.New("el recurso ya existe")
	//ErrUnauthorized reutilizable
	ErrUnauthorized = errors.New("no autorizado")
	//ErrForgidden reutilizable
	ErrForgidden = errors.New("acceso prohibido")
	//ErrInvalidInput reutilizable
	ErrInvalidInput = errors.New("datos de entrada inválidos")
	//ErrInternal reutilizable
	ErrInternal = errors.New("error interno")
)

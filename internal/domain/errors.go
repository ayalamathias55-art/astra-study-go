package domain

import "errors"

var (
	// ErrNotFound indica que el recurso solicitado no existe.
	ErrNotFound = errors.New("recurso no encontrado")
	// ErrInvalidInput indica que los datos ingresados no cumplen las reglas de validación.
	ErrInvalidInput = errors.New("datos de entrada inválidos")
	// ErrAIUnavailable indica un fallo al comunicarse o interpretar la respuesta de la IA.
	ErrAIUnavailable = errors.New("servicio de IA no disponible")
)

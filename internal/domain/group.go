package domain

import "errors"

// Group representa un workspace o equipo dentro del ERP.
// Los usuarios pertenecen a grupos y sus permisos son específicos por grupo.
type Group struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Category string   `json:"category"`
	Level    string   `json:"level"`
	AuthorID string   `json:"authorId"` // ID del usuario que creó el grupo
	MemberIDs []string `json:"memberIds"`
	Status   string   `json:"status"` // "active" | "inactive"
}

// CreateGroupInput es lo que necesita el servicio para crear un grupo.
type CreateGroupInput struct {
	Name     string
	Category string
	Level    string
	AuthorID string // viene del header X-User-Id que inyecta el Gateway
}

// UpdateGroupInput contiene los campos editables. Punteros = opcionales.
type UpdateGroupInput struct {
	Name     *string
	Category *string
	Level    *string
	Status   *string
}

var (
	ErrGroupNotFound    = errors.New("grupo no encontrado")
	ErrUserNotFound     = errors.New("usuario no encontrado")
	ErrUserAlreadyMember = errors.New("el usuario ya es miembro del grupo")
	ErrUserNotMember    = errors.New("el usuario no es miembro del grupo")
)

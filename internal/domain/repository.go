package domain

import "context"

type GroupRepository interface {
	GetAll(ctx context.Context) ([]Group, error)
	GetByID(ctx context.Context, id string) (*Group, error)
	Create(ctx context.Context, input CreateGroupInput) (*Group, error)
	Update(ctx context.Context, id string, input UpdateGroupInput) (*Group, error)
	Delete(ctx context.Context, id string) error

	// Gestión de miembros
	AddMember(ctx context.Context, groupID, userID string) error
	RemoveMember(ctx context.Context, groupID, userID string) error
	GetMembers(ctx context.Context, groupID string) ([]string, error)
}

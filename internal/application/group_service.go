package application

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/luuboon/erp-group-service/internal/domain"
)

// GroupService contiene la lógica de negocio.
//
// A diferencia del UserService, este necesita comunicarse con el
// User Service para validar que un usuario existe antes de agregarlo
// como miembro. Esto es comunicación service-to-service interna.
type GroupService struct {
	repo           domain.GroupRepository
	userServiceURL string
	gatewaySecret  string
	httpClient     *http.Client
}

func NewGroupService(repo domain.GroupRepository) *GroupService {
	return &GroupService{
		repo:           repo,
		userServiceURL: getEnv("USER_SERVICE_URL", "http://localhost:3001"),
		gatewaySecret:  os.Getenv("GATEWAY_SECRET"),
		httpClient:     &http.Client{},
	}
}

// GetAll devuelve todos los grupos.
func (s *GroupService) GetAll(ctx context.Context) ([]domain.Group, error) {
	return s.repo.GetAll(ctx)
}

// GetByID busca un grupo por ID.
func (s *GroupService) GetByID(ctx context.Context, id string) (*domain.Group, error) {
	return s.repo.GetByID(ctx, id)
}

// CreateGroup crea un grupo nuevo.
// El AuthorID viene del header X-User-Id que inyecta el Gateway —
// así sabemos quién creó el grupo sin que el frontend lo envíe.
func (s *GroupService) CreateGroup(ctx context.Context, input domain.CreateGroupInput) (*domain.Group, error) {
	if input.Name == "" {
		return nil, fmt.Errorf("nombre del grupo es requerido")
	}

	return s.repo.Create(ctx, input)
}

// UpdateGroup modifica los datos de un grupo.
func (s *GroupService) UpdateGroup(ctx context.Context, id string, input domain.UpdateGroupInput) (*domain.Group, error) {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, input)
}

// DeleteGroup elimina un grupo.
func (s *GroupService) DeleteGroup(ctx context.Context, id string) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

// AddMember agrega un usuario como miembro del grupo.
//
// Flujo:
//  1. Verificar que el grupo existe
//  2. Verificar que el usuario existe (llamando al User Service)
//  3. Agregar el miembro
func (s *GroupService) AddMember(ctx context.Context, groupID, userID string) error {
	// 1. Verificar que el grupo existe
	_, err := s.repo.GetByID(ctx, groupID)
	if err != nil {
		return err
	}

	// 2. Verificar que el usuario existe en el User Service
	// Esta es la comunicación service-to-service interna.
	// Usamos X-Gateway-Secret para identificarnos.
	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("%s/users/%s", s.userServiceURL, userID), nil)
	if err != nil {
		return fmt.Errorf("creando request al User Service: %w", err)
	}
	req.Header.Set("X-Gateway-Secret", s.gatewaySecret)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("llamando al User Service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return domain.ErrUserNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("User Service respondió con %d", resp.StatusCode)
	}

	// 3. Agregar miembro
	return s.repo.AddMember(ctx, groupID, userID)
}

// RemoveMember quita un usuario del grupo.
func (s *GroupService) RemoveMember(ctx context.Context, groupID, userID string) error {
	_, err := s.repo.GetByID(ctx, groupID)
	if err != nil {
		return err
	}
	return s.repo.RemoveMember(ctx, groupID, userID)
}

// GetMembers devuelve los IDs de los miembros de un grupo.
func (s *GroupService) GetMembers(ctx context.Context, groupID string) ([]string, error) {
	_, err := s.repo.GetByID(ctx, groupID)
	if err != nil {
		return nil, err
	}
	return s.repo.GetMembers(ctx, groupID)
}

// userExistsResponse es el shape mínimo que esperamos del User Service
type userExistsResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

func parseUserResponse(body []byte) bool {
	var res userExistsResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return false
	}
	return len(res.Data) > 0
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

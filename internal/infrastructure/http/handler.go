package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/luuboon/erp-group-service/internal/application"
	"github.com/luuboon/erp-group-service/internal/domain"
	"github.com/luuboon/erp-group-service/internal/dto"
)

type GroupHandler struct {
	svc *application.GroupService
}

func NewGroupHandler(svc *application.GroupService) *GroupHandler {
	return &GroupHandler{svc: svc}
}

// GET /groups
func (h *GroupHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	groups, err := h.svc.GetAll(r.Context())
	if err != nil {
		dto.InternalError(w, "Error al obtener grupos")
		return
	}
	dto.OK(w, groups...)
}

// GET /groups/:id
func (h *GroupHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	group, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if err == domain.ErrGroupNotFound {
			dto.NotFound(w, "Grupo no encontrado")
			return
		}
		dto.InternalError(w, "Error al obtener grupo")
		return
	}
	dto.OK(w, *group)
}

// POST /groups
func (h *GroupHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		dto.BadRequest(w, "Body JSON inválido")
		return
	}
	if msg := req.Validate(); msg != "" {
		dto.BadRequest(w, msg)
		return
	}

	// El autor del grupo es quien hace el request (viene del Gateway)
	authorID := GetRequesterID(r)

	group, err := h.svc.CreateGroup(r.Context(), domain.CreateGroupInput{
		Name:     req.Name,
		Category: req.Category,
		Level:    req.Level,
		AuthorID: authorID,
	})
	if err != nil {
		dto.InternalError(w, "Error al crear grupo")
		return
	}
	dto.Created(w, *group)
}

// PATCH /groups/:id
func (h *GroupHandler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req dto.UpdateGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		dto.BadRequest(w, "Body JSON inválido")
		return
	}

	group, err := h.svc.UpdateGroup(r.Context(), id, domain.UpdateGroupInput{
		Name:     req.Name,
		Category: req.Category,
		Level:    req.Level,
		Status:   req.Status,
	})
	if err != nil {
		if err == domain.ErrGroupNotFound {
			dto.NotFound(w, "Grupo no encontrado")
			return
		}
		dto.InternalError(w, "Error al actualizar grupo")
		return
	}
	dto.OK(w, *group)
}

// DELETE /groups/:id
func (h *GroupHandler) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.DeleteGroup(r.Context(), id); err != nil {
		if err == domain.ErrGroupNotFound {
			dto.NotFound(w, "Grupo no encontrado")
			return
		}
		dto.InternalError(w, "Error al eliminar grupo")
		return
	}
	dto.OK[map[string]string](w, map[string]string{"deleted": id})
}

// POST /groups/:id/members
func (h *GroupHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	groupID := chi.URLParam(r, "id")

	var req dto.AddMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		dto.BadRequest(w, "Body JSON inválido")
		return
	}
	if msg := req.Validate(); msg != "" {
		dto.BadRequest(w, msg)
		return
	}

	if err := h.svc.AddMember(r.Context(), groupID, req.UserID); err != nil {
		switch err {
		case domain.ErrGroupNotFound:
			dto.NotFound(w, "Grupo no encontrado")
		case domain.ErrUserNotFound:
			dto.NotFound(w, "Usuario no encontrado")
		case domain.ErrUserAlreadyMember:
			dto.Conflict(w, "El usuario ya es miembro del grupo")
		default:
			dto.InternalError(w, "Error al agregar miembro")
		}
		return
	}
	dto.OK[map[string]string](w, map[string]string{"added": req.UserID, "group": groupID})
}

// DELETE /groups/:id/members/:userId
func (h *GroupHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	groupID := chi.URLParam(r, "id")
	userID  := chi.URLParam(r, "userId")

	if err := h.svc.RemoveMember(r.Context(), groupID, userID); err != nil {
		switch err {
		case domain.ErrGroupNotFound:
			dto.NotFound(w, "Grupo no encontrado")
		case domain.ErrUserNotMember:
			dto.NotFound(w, "El usuario no es miembro de este grupo")
		default:
			dto.InternalError(w, "Error al eliminar miembro")
		}
		return
	}
	dto.OK[map[string]string](w, map[string]string{"removed": userID, "group": groupID})
}

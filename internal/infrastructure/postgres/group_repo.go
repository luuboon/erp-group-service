package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/luuboon/erp-group-service/internal/domain"
)

type GroupRepository struct {
	pool *pgxpool.Pool
}

func NewGroupRepository(pool *pgxpool.Pool) *GroupRepository {
	return &GroupRepository{pool: pool}
}

func (r *GroupRepository) GetAll(ctx context.Context) ([]domain.Group, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			g.id, g.name, g.category, g.level, g.author_id, g.status,
			COALESCE(array_agg(gm.user_id) FILTER (WHERE gm.user_id IS NOT NULL), '{}') as member_ids
		FROM groups g
		LEFT JOIN group_members gm ON g.id = gm.group_id
		GROUP BY g.id
		ORDER BY g.name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query GetAll: %w", err)
	}
	defer rows.Close()

	var groups []domain.Group
	for rows.Next() {
		g, err := scanGroup(rows)
		if err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}

	if groups == nil {
		groups = []domain.Group{}
	}
	return groups, nil
}

func (r *GroupRepository) GetByID(ctx context.Context, id string) (*domain.Group, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT
			g.id, g.name, g.category, g.level, g.author_id, g.status,
			COALESCE(array_agg(gm.user_id) FILTER (WHERE gm.user_id IS NOT NULL), '{}') as member_ids
		FROM groups g
		LEFT JOIN group_members gm ON g.id = gm.group_id
		WHERE g.id = $1
		GROUP BY g.id
	`, id)

	g, err := scanGroup(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrGroupNotFound
		}
		return nil, fmt.Errorf("query GetByID: %w", err)
	}
	return &g, nil
}

func (r *GroupRepository) Create(ctx context.Context, input domain.CreateGroupInput) (*domain.Group, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO groups (name, category, level, author_id, status)
		VALUES ($1, $2, $3, $4, 'active')
		RETURNING id, name, category, level, author_id, status
	`, input.Name, input.Category, input.Level, input.AuthorID)

	var g domain.Group
	err := row.Scan(&g.ID, &g.Name, &g.Category, &g.Level, &g.AuthorID, &g.Status)
	if err != nil {
		return nil, fmt.Errorf("insertando grupo: %w", err)
	}
	g.MemberIDs = []string{}
	return &g, nil
}

func (r *GroupRepository) Update(ctx context.Context, id string, input domain.UpdateGroupInput) (*domain.Group, error) {
	setParts := []string{}
	args := []any{}
	idx := 1

	if input.Name != nil {
		setParts = append(setParts, fmt.Sprintf("name = $%d", idx))
		args = append(args, *input.Name)
		idx++
	}
	if input.Category != nil {
		setParts = append(setParts, fmt.Sprintf("category = $%d", idx))
		args = append(args, *input.Category)
		idx++
	}
	if input.Level != nil {
		setParts = append(setParts, fmt.Sprintf("level = $%d", idx))
		args = append(args, *input.Level)
		idx++
	}
	if input.Status != nil {
		setParts = append(setParts, fmt.Sprintf("status = $%d", idx))
		args = append(args, *input.Status)
		idx++
	}

	if len(setParts) == 0 {
		return r.GetByID(ctx, id)
	}

	args = append(args, id)
	query := fmt.Sprintf(`
		UPDATE groups SET %s WHERE id = $%d
		RETURNING id, name, category, level, author_id, status
	`, strings.Join(setParts, ", "), idx)

	row := r.pool.QueryRow(ctx, query, args...)
	var g domain.Group
	err := row.Scan(&g.ID, &g.Name, &g.Category, &g.Level, &g.AuthorID, &g.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrGroupNotFound
		}
		return nil, fmt.Errorf("actualizando grupo: %w", err)
	}

	members, _ := r.GetMembers(ctx, id)
	g.MemberIDs = members
	return &g, nil
}

func (r *GroupRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM groups WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("eliminando grupo: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrGroupNotFound
	}
	return nil
}

func (r *GroupRepository) AddMember(ctx context.Context, groupID, userID string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO group_members (group_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, groupID, userID)
	if err != nil {
		return fmt.Errorf("agregando miembro: %w", err)
	}
	return nil
}

func (r *GroupRepository) RemoveMember(ctx context.Context, groupID, userID string) error {
	result, err := r.pool.Exec(ctx, `
		DELETE FROM group_members WHERE group_id = $1 AND user_id = $2
	`, groupID, userID)
	if err != nil {
		return fmt.Errorf("eliminando miembro: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrUserNotMember
	}
	return nil
}

func (r *GroupRepository) GetMembers(ctx context.Context, groupID string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT user_id FROM group_members WHERE group_id = $1
	`, groupID)
	if err != nil {
		return nil, fmt.Errorf("obteniendo miembros: %w", err)
	}
	defer rows.Close()

	var members []string
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			return nil, err
		}
		members = append(members, uid)
	}
	if members == nil {
		members = []string{}
	}
	return members, nil
}

// scanner unifica pgx.Row y pgx.Rows
type scanner interface {
	Scan(dest ...any) error
}

func scanGroup(s scanner) (domain.Group, error) {
	var g domain.Group
	var memberIDs []string
	err := s.Scan(&g.ID, &g.Name, &g.Category, &g.Level, &g.AuthorID, &g.Status, &memberIDs)
	if err != nil {
		return domain.Group{}, err
	}
	if memberIDs == nil {
		memberIDs = []string{}
	}
	g.MemberIDs = memberIDs
	return g, nil
}

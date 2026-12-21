package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type EntityRepo struct {
	db bun.IDB
}

func NewEntityRepo(db bun.IDB) EntityRepo {
	return EntityRepo{db: db}
}

func (r EntityRepo) CreateGroup(ctx context.Context, g domain.Group) error {
	m := toGroupModel(g)
	if _, err := r.db.NewInsert().Model(&m).Exec(ctx); err != nil {
		return fmt.Errorf("insert group: %w", err)
	}
	return nil
}

func (r EntityRepo) UpdateGroup(ctx context.Context, id uuid.UUID, metadata map[string]any) error {
	res, err := r.db.NewUpdate().
		Model(&groupModel{ID: id}).
		Set("metadata = ?", metadata).
		WherePK().
		Exec(ctx)
	return execErr("update group", res, err)
}

func (r EntityRepo) DeleteGroup(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.NewDelete().Model(&groupModel{ID: id}).WherePK().Exec(ctx)
	return execErr("delete group", res, err)
}

func (r EntityRepo) GroupInfo(ctx context.Context, id uuid.UUID, p domain.EntityPagination) (domain.GroupInfo, error) {
	var g groupModel
	if err := r.db.NewSelect().Model(&g).Where("id = ?", id).Scan(ctx); err != nil {
		return domain.GroupInfo{}, queryErr("select group", err)
	}

	var ms []memberModel
	q := r.db.NewSelect().
		Model(&ms).
		Where("group_id = ?", id).
		Order("id ASC").
		Limit(p.Limit)
	if p.Cursor != uuid.Nil {
		q = q.Where("id > ?", p.Cursor)
	}
	if err := q.Scan(ctx); err != nil {
		return domain.GroupInfo{}, fmt.Errorf("select group members: %w", err)
	}

	members := make([]domain.Member, 0, len(ms))
	for _, m := range ms {
		members = append(members, m.toDomain())
	}
	return domain.GroupInfo{Group: g.toDomain(), Members: members, Pagination: p}, nil
}

func (r EntityRepo) CreateMember(ctx context.Context, m domain.Member) error {
	mdl := toMemberModel(m)
	if _, err := r.db.NewInsert().Model(&mdl).Exec(ctx); err != nil {
		return fmt.Errorf("insert member: %w", err)
	}
	return nil
}

func (r EntityRepo) UpdateMember(ctx context.Context, groupID, id uuid.UUID, metadata map[string]any) error {
	res, err := r.db.NewUpdate().
		Model(&memberModel{ID: id}).
		Set("metadata = ?", metadata).
		WherePK().
		Where("group_id = ?", groupID).
		Exec(ctx)
	return execErr("update member", res, err)
}

func (r EntityRepo) DeleteMember(ctx context.Context, groupID, id uuid.UUID) error {
	res, err := r.db.NewDelete().
		Model(&memberModel{ID: id}).
		WherePK().
		Where("group_id = ?", groupID).
		Exec(ctx)
	return execErr("delete member", res, err)
}

func (r EntityRepo) Member(ctx context.Context, id uuid.UUID) (domain.Member, error) {
	var m memberModel
	if err := r.db.NewSelect().Model(&m).Where("id = ?", id).Scan(ctx); err != nil {
		return domain.Member{}, queryErr("select member", err)
	}
	return m.toDomain(), nil
}

func queryErr(op string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%s: %w", op, domain.ErrNotFound)
	}
	return fmt.Errorf("%s: %w", op, err)
}

// no rows changed means not found
func execErr(op string, res sql.Result, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if n == 0 {
		return fmt.Errorf("%s: %w", op, domain.ErrNotFound)
	}
	return nil
}

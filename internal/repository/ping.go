package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/uptrace/bun"
)

type PingRepo struct {
	db bun.IDB
}

func NewPingRepo(db bun.IDB) PingRepo {
	return PingRepo{db: db}
}

// if postgres rejects the batch for bad data, insert one by one and drop the bad pings
func (r PingRepo) SavePings(ctx context.Context, pings []domain.Ping) error {
	if len(pings) == 0 {
		return nil
	}

	ms := make([]pingModel, 0, len(pings))
	for _, p := range pings {
		ms = append(ms, toPingModel(p))
	}

	err := r.insert(ctx, ms)
	if !isRejectedData(err) {
		return err
	}

	slog.WarnContext(ctx, "batch insert rejected, inserting pings one by one", "error", err)
	for _, m := range ms {
		err := r.insert(ctx, []pingModel{m})
		if isRejectedData(err) {
			slog.WarnContext(ctx, "dropping rejected ping", "member_id", m.MemberID, "group_id", m.GroupID, "error", err)
			continue
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (r PingRepo) insert(ctx context.Context, ms []pingModel) error {
	_, err := r.db.NewInsert().
		Model(&ms).
		Column("member_id", "group_id", "lat", "lng", "received_at").
		On("CONFLICT DO NOTHING").
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("insert pings: %w", err)
	}
	return nil
}

// class 22 is bad data, class 23 is a broken constraint
func isRejectedData(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && (strings.HasPrefix(pgErr.Code, "22") || strings.HasPrefix(pgErr.Code, "23"))
}

// group_id lets the query use the primary key
func (r PingRepo) MemberPings(ctx context.Context, groupID, memberID uuid.UUID, p domain.PingPagination) ([]domain.Ping, error) {
	q := r.db.NewSelect().
		Where("group_id = ?", groupID).
		Where("member_id = ?", memberID).
		Where("received_at >= ? AND received_at <= ?", p.Start, p.End).
		Order("received_at ASC")
	if !p.Cursor.IsZero() {
		q = q.Where("received_at > ?", p.Cursor)
	}
	return r.selectPings(ctx, q, p.Limit)
}

func (r PingRepo) GroupPings(ctx context.Context, groupID uuid.UUID, p domain.PingPagination) ([]domain.Ping, error) {
	q := r.db.NewSelect().
		Where("group_id = ?", groupID).
		Where("received_at >= ? AND received_at <= ?", p.Start, p.End).
		Order("received_at ASC", "member_id ASC")
	if !p.Cursor.IsZero() {
		// the plain time bound lets timescale skip chunks the row comparison cannot
		q = q.Where("received_at >= ?", p.Cursor).
			Where("(received_at, member_id) > (?, ?)", p.Cursor, p.CursorMemberID)
	}
	return r.selectPings(ctx, q, p.Limit)
}

func (r PingRepo) selectPings(ctx context.Context, q *bun.SelectQuery, limit int) ([]domain.Ping, error) {
	var ms []pingModel
	if err := q.Model(&ms).Limit(limit).Scan(ctx); err != nil {
		return nil, fmt.Errorf("select pings: %w", err)
	}

	pings := make([]domain.Ping, 0, len(ms))
	for _, m := range ms {
		pings = append(pings, m.toDomain())
	}
	return pings, nil
}

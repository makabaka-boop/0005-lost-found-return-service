package repository

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"

	"lostfound/internal/model"
)

// ItemFilter 列表检索过滤条件。
type ItemFilter struct {
	Type     *model.ItemType
	Category *string
	Status   *model.ItemStatus
	Keyword  *string
	Location *string
	From     *string
	To       *string
	Page     int
	PageSize int
}

// ItemRepository 管理物品持久化。
type ItemRepository struct {
	q Q
}

func NewItemRepository(q Q) *ItemRepository {
	return &ItemRepository{q: q}
}

// Create 新建物品并返回。
func (r *ItemRepository) Create(ctx context.Context, item *model.Item) (*model.Item, error) {
	out := &model.Item{}
	err := r.q.QueryRow(ctx,
		`INSERT INTO items (type, title, category, location, occurred_at, contact, contact_type, description, status, publisher_id)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		 RETURNING id, type, title, category, location, occurred_at, contact, contact_type, description, status, publisher_id, created_at, updated_at`,
		item.Type, item.Title, item.Category, item.Location, item.OccurredAt, item.Contact,
		item.ContactType, item.Description, item.Status, item.PublisherID).
		Scan(&out.ID, &out.Type, &out.Title, &out.Category, &out.Location, &out.OccurredAt,
			&out.Contact, &out.ContactType, &out.Description, &out.Status, &out.PublisherID,
			&out.CreatedAt, &out.UpdatedAt)
	return out, err
}

// GetByID 按 ID 查询，找不到返回 pgx.ErrNoRows。
func (r *ItemRepository) GetByID(ctx context.Context, id int64) (*model.Item, bool, error) {
	item := &model.Item{}
	err := r.q.QueryRow(ctx, itemSelect+` WHERE i.id = $1`, id).
		Scan(&item.ID, &item.Type, &item.Title, &item.Category, &item.Location, &item.OccurredAt,
			&item.Contact, &item.ContactType, &item.Description, &item.Status, &item.PublisherID,
			&item.CreatedAt, &item.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return item, true, nil
}

// List 依据过滤条件分页返回。
func (r *ItemRepository) List(ctx context.Context, f ItemFilter) ([]model.Item, int64, error) {
	query := newFilterQuery()

	if f.Type != nil {
		query.addParameter(` AND type = `+query.nextParameter(), string(*f.Type))
	}
	if f.Category != nil {
		query.addParameter(` AND category = `+query.nextParameter(), *f.Category)
	}
	if f.Status != nil {
		query.addParameter(` AND status = `+query.nextParameter(), string(*f.Status))
	}
	if f.Keyword != nil && *f.Keyword != "" {
		parameter := query.nextParameter()
		query.addParameter(` AND (title ILIKE `+parameter+` OR description ILIKE `+parameter+`)`, "%"+*f.Keyword+"%")
	}
	if f.Location != nil && *f.Location != "" {
		query.addParameter(` AND location ILIKE `+query.nextParameter(), "%"+*f.Location+"%")
	}
	if f.From != nil && *f.From != "" {
		query.addParameter(` AND occurred_at >= `+query.nextParameter(), *f.From)
	}
	if f.To != nil && *f.To != "" {
		query.addParameter(` AND occurred_at <= `+query.nextParameter(), *f.To)
	} else {
		// 未显式指定时间上界时，默认不出现在未来发生的记录。
		query.addCondition(` AND occurred_at <= now()`)
	}

	var total int64
	if err := r.q.QueryRow(ctx, `SELECT count(*) FROM items`+query.where, query.args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limitParameter := `$` + itoa(len(query.args)+1)
	offsetParameter := `$` + itoa(len(query.args)+2)
	args := append([]interface{}{}, query.args...)
	args = append(args, f.PageSize, (f.Page-1)*f.PageSize)
	limit := ` LIMIT ` + limitParameter + ` OFFSET ` + offsetParameter
	rows, err := r.q.Query(ctx, itemSelect+query.where+` ORDER BY created_at DESC`+limit, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.Item, 0, f.PageSize)
	for rows.Next() {
		var it model.Item
		if err := rows.Scan(&it.ID, &it.Type, &it.Title, &it.Category, &it.Location, &it.OccurredAt,
			&it.Contact, &it.ContactType, &it.Description, &it.Status, &it.PublisherID,
			&it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	return items, total, rows.Err()
}

// UpdateStatusTx 在事务内更新物品状态并返回更新后的物品。
func (r *ItemRepository) UpdateStatusTx(ctx context.Context, tx pgx.Tx, id int64, to model.ItemStatus) (*model.Item, error) {
	out := &model.Item{}
	err := tx.QueryRow(ctx,
		`UPDATE items SET status = $2, updated_at = now() WHERE id = $1
		 RETURNING id, type, title, category, location, occurred_at, contact, contact_type, description, status, publisher_id, created_at, updated_at`,
		id, to).
		Scan(&out.ID, &out.Type, &out.Title, &out.Category, &out.Location, &out.OccurredAt,
			&out.Contact, &out.ContactType, &out.Description, &out.Status, &out.PublisherID,
			&out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return out, nil
}

const itemSelect = `SELECT i.id, i.type, i.title, i.category, i.location, i.occurred_at, i.contact, i.contact_type, i.description, i.status, i.publisher_id, i.created_at, i.updated_at FROM items i`

func itoa(n int) string {
	return strconv.Itoa(n)
}

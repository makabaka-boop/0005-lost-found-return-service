package repository

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"lostfound/internal/model"
)

var placeholderRe = regexp.MustCompile(`\$[0-9]+`)

var errPlaceholderMismatch = fmt.Errorf("param count mismatch: SQL placeholder count != args count")

type fakeRow struct{ err error }

func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) == 1 {
		if p, ok := dest[0].(*int64); ok {
			*p = 0
		}
	}
	return nil
}

type fakeRows struct{}

func (fakeRows) Close()                                    {}
func (fakeRows) Err() error                                { return nil }
func (fakeRows) CommandTag() pgconn.CommandTag             { return pgconn.CommandTag{} }
func (fakeRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (fakeRows) Next() bool                                { return false }
func (fakeRows) Scan(dest ...any) error                    { return nil }
func (fakeRows) Values() ([]any, error)                    { return nil, nil }
func (fakeRows) RawValues() [][]byte                       { return nil }
func (fakeRows) Conn() *pgx.Conn                           { return nil }

type recordingQ struct {
	countSQL  string
	countArgs []any
}

func (q *recordingQ) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (q *recordingQ) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return fakeRows{}, nil
}

func (q *recordingQ) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	q.countSQL = sql
	q.countArgs = args
	if len(placeholderRe.FindAllString(sql, -1)) != len(args) {
		return fakeRow{err: errPlaceholderMismatch}
	}
	return fakeRow{}
}

func TestItemRepositoryListWithoutTo(t *testing.T) {
	q := &recordingQ{}
	repo := NewItemRepository(q)

	typ := model.ItemTypeLost
	status := model.StatusPending
	f := ItemFilter{Type: &typ, Status: &status, Page: 1, PageSize: 20}

	items, _, err := repo.List(context.Background(), f)
	if err != nil {
		t.Fatalf("GET /api/v1/items without 'to' must succeed, got error: %v (sql=%q args=%v)", err, q.countSQL, q.countArgs)
	}
	if len(items) != 0 {
		t.Fatalf("expected zero items from fake rows, got %d", len(items))
	}
}

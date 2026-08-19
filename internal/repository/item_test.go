package repository

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// placeholderRe 匹配 SQL 中的位置参数占位符，例如 $1、$2。
var placeholderRe = regexp.MustCompile(`\$\d+`)

func countPlaceholders(sql string) int {
	return len(placeholderRe.FindAllString(sql, -1))
}

// argCountQ 是一个仅校验占位符数量与实参数量是否一致的假执行器。
// pgx 在占位符与实参数量不匹配时会直接返回错误，最终被上层转成 500。
type argCountQ struct {
	countArgs []interface{}
}

func (q *argCountQ) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	if countPlaceholders(sql) != len(args) {
		return pgconn.CommandTag{}, fmt.Errorf("placeholder/arg mismatch: %q with %d args", sql, len(args))
	}
	return pgconn.CommandTag{}, nil
}

func (q *argCountQ) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	if countPlaceholders(sql) != len(args) {
		return nil, fmt.Errorf("placeholder/arg mismatch: %q with %d args", sql, len(args))
	}
	return emptyRows{}, nil
}

func (q *argCountQ) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	q.countArgs = args
	if countPlaceholders(sql) != len(args) {
		return errRow{err: fmt.Errorf("placeholder/arg mismatch: %q with %d args", sql, len(args))}
	}
	return okRow{}
}

type errRow struct{ err error }

func (r errRow) Scan(dest ...interface{}) error { return r.err }

type okRow struct{}

func (r okRow) Scan(dest ...interface{}) error {
	if len(dest) > 0 {
		if p, ok := dest[0].(*int64); ok {
			*p = 0
		}
	}
	return nil
}

type emptyRows struct{}

func (emptyRows) Close()                                       {}
func (emptyRows) Err() error                                   { return nil }
func (emptyRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (emptyRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (emptyRows) Next() bool                                   { return false }
func (emptyRows) Scan(dest ...interface{}) error               { return nil }
func (emptyRows) Values() ([]interface{}, error)               { return nil, nil }
func (emptyRows) RawValues() [][]byte                          { return nil }
func (emptyRows) Conn() *pgx.Conn                              { return nil }

// TestItemListWithoutToDoesNotFail 复现列表查询在未携带 to 参数时的缺陷：
// repository.List 会在未显式指定时间上界时拼接 `occurred_at <= now()` 字面量，
// 但同时向实参列表追加一个 nil，导致占位符数量与实参数量不一致，pgx 报错，
// 上游将其包装成 500 internal server error。
func TestItemListWithoutToDoesNotFail(t *testing.T) {
	q := &argCountQ{}
	repo := NewItemRepository(q)

	_, _, err := repo.List(context.Background(), ItemFilter{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("List without 'to' should succeed, got error: %v", err)
	}
}

package repository

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// fakeQ 捕获 List 构造的 SQL 与参数，并按 pgx 的方式拒绝「参数多于占位符」的查询。
// 用于在不依赖真实数据库的前提下复现 SQL 拼装缺陷。
type fakeQ struct {
	countSQL  string
	countArgs []interface{}
	listSQL   string
	listArgs  []interface{}
}

func (f *fakeQ) Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (f *fakeQ) QueryRow(_ context.Context, sql string, args ...interface{}) pgx.Row {
	f.countSQL = sql
	f.countArgs = args
	return &fakeRow{q: f}
}

func (f *fakeQ) Query(_ context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	f.listSQL = sql
	f.listArgs = args
	return &fakeRows{}, nil
}

type fakeRow struct {
	q *fakeQ
}

func (r *fakeRow) Scan(dest ...interface{}) error {
	if len(r.q.countArgs) > countPlaceholders(r.q.countSQL) {
		return fmt.Errorf("extraneous argument: %d args for %d placeholders (pgx: extra argument to query)",
			len(r.q.countArgs), countPlaceholders(r.q.countSQL))
	}
	if len(dest) > 0 {
		if p, ok := dest[0].(*int64); ok {
			*p = 1
		}
	}
	return nil
}

type fakeRows struct{}

func (r *fakeRows) Close()                                        {}
func (r *fakeRows) Err() error                                    { return nil }
func (r *fakeRows) CommandTag() pgconn.CommandTag                 { return pgconn.CommandTag{} }
func (r *fakeRows) FieldDescriptions() []pgconn.FieldDescription  { return nil }
func (r *fakeRows) Next() bool                                    { return false }
func (r *fakeRows) Scan(...interface{}) error                     { return nil }
func (r *fakeRows) Values() ([]interface{}, error)                { return nil, nil }
func (r *fakeRows) RawValues() [][]byte                           { return nil }
func (r *fakeRows) Conn() *pgx.Conn                               { return nil }

// countPlaceholders 统计 SQL 中形如 $1、$2 的位置占位符数量。
func countPlaceholders(sql string) int {
	n := 0
	for i := 0; i < len(sql); i++ {
		if sql[i] == '$' && i+1 < len(sql) && sql[i+1] >= '0' && sql[i+1] <= '9' {
			n++
			i++
		}
	}
	return n
}

// TestItemListWithoutTo 复现：不带 to 的常规列表检索应当正常返回，当前却因
// SQL 额外塞入一个没有占位符的参数（nil）而报错，进而被 service 转成 500。
// 修复后该用例应当通过。
func TestItemListWithoutTo(t *testing.T) {
	q := &fakeQ{}
	repo := NewItemRepository(q)

	items, total, err := repo.List(context.Background(), ItemFilter{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("list without to failed (expected success): %v\ncountSQL=%s\ncountArgs=%v\nplaceholders=%d",
			err, q.countSQL, q.countArgs, countPlaceholders(q.countSQL))
	}
	if total != 1 || len(items) != 0 {
		t.Fatalf("unexpected total=%d items=%d", total, len(items))
	}
}

// TestItemListWithTo 对照：显式传 to 时列表检索能正常返回。
func TestItemListWithTo(t *testing.T) {
	q := &fakeQ{}
	repo := NewItemRepository(q)

	to := "2024-01-01T00:00:00Z"
	_, _, err := repo.List(context.Background(), ItemFilter{To: &to, Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("list with to failed (expected success): %v", err)
	}
}

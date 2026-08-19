package repository

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// recordingQ 记录执行过的 SQL，用于断言仓储层生成的过滤条件。
// 通知相关的缺陷位于 SQL 过滤条件缺失，因此直接断言 SQL 是否包含 read 过滤。
type recordingQ struct {
	sqls []string
}

func (q *recordingQ) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	q.sqls = append(q.sqls, sql)
	return pgconn.CommandTag{}, nil
}

func (q *recordingQ) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	q.sqls = append(q.sqls, sql)
	return nil, errors.New("not implemented in fake")
}

type errRow struct{ err error }

func (r errRow) Scan(dest ...interface{}) error { return r.err }

func (q *recordingQ) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	q.sqls = append(q.sqls, sql)
	return errRow{err: errors.New("not implemented in fake")}
}

func (q *recordingQ) last() string {
	return q.sqls[len(q.sqls)-1]
}

// wherePart 返回 SQL 中 WHERE 及之后的部分（小写），用于只检查过滤条件，
// 避免误命中 SELECT 列表里的 read 列。
func wherePart(sql string) string {
	lower := strings.ToLower(sql)
	if i := strings.Index(lower, "where"); i >= 0 {
		return lower[i:]
	}
	return lower
}

// TestNotificationQueriesFilterUnread 验证通知拉取与未读统计都必须只针对未读记录。
//
// 缺陷表现：用户调用 read-all 把全部通知标记为已读后，再次拉取
// /api/v1/notifications 时，已读消息仍混在下发列表里，unread 也始终等于
// 这批通知的总数而不是归零。根因是通知列表与未读计数的 SQL 都没有按 read=false
// 过滤。本测试不依赖外部数据库，直接校验仓储层生成的过滤条件。
func TestNotificationQueriesFilterUnread(t *testing.T) {
	// 1) 通知列表：必须只返回未读通知（WHERE 需包含 read 过滤）。
	q1 := &recordingQ{}
	repo1 := NewNotificationRepository(q1)
	_, _ = repo1.ListByUser(context.Background(), 1, 20)
	if wp := wherePart(q1.last()); !strings.Contains(wp, "read") {
		t.Fatalf("ListByUser 必须按 read 状态过滤未读通知，当前 SQL 缺少 read 过滤: %s", q1.last())
	}

	// 2) 未读计数：必须只统计未读通知（WHERE 需包含 read 过滤）。
	q2 := &recordingQ{}
	repo2 := NewNotificationRepository(q2)
	_, _ = repo2.CountUnread(context.Background(), 1)
	if wp := wherePart(q2.last()); !strings.Contains(wp, "read") {
		t.Fatalf("CountUnread 必须只统计未读通知（read=false），当前 SQL 缺少 read 过滤: %s", q2.last())
	}
}

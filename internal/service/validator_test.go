package service

import (
	"testing"

	"lostfound/internal/model"
)

func TestValidateItem(t *testing.T) {
	v := &Validator{}
	valid := ItemInput{
		Type:       model.ItemTypeLost,
		Title:      "丢失的校园卡",
		Category:   "证件",
		Location:   "图书馆",
		OccurredAt: "2024-01-01T10:00:00Z",
		Contact:    "13800138000",
	}
	cases := []struct {
		name   string
		mutate func(*ItemInput)
		field  string
	}{
		{"type非法", func(in *ItemInput) { in.Type = "X" }, "type"},
		{"标题为空", func(in *ItemInput) { in.Title = "" }, "title"},
		{"类别非法", func(in *ItemInput) { in.Category = "电子" }, "category"},
		{"地点为空", func(in *ItemInput) { in.Location = "  " }, "location"},
		{"时间格式非法", func(in *ItemInput) { in.OccurredAt = "not-a-time" }, "occurred_at"},
		{"时间在未来", func(in *ItemInput) { in.OccurredAt = "2099-01-01T10:00:00Z" }, "occurred_at"},
		{"联系方式非法", func(in *ItemInput) { in.Contact = "123" }, "contact"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := valid
			c.mutate(&in)
			_, err := v.ValidateItem(in)
			if err == nil {
				t.Fatalf("expected validation error")
			}
			if err.Field != c.field {
				t.Fatalf("expected field %q, got %q", c.field, err.Field)
			}
		})
	}
}

func TestValidateItemOk(t *testing.T) {
	v := &Validator{}
	in := ItemInput{
		Type:       model.ItemTypeFound,
		Title:      "捡到钥匙",
		Category:   "钥匙",
		Location:   "食堂",
		OccurredAt: "2024-01-01T10:00:00Z",
		Contact:    "someone@example.com",
	}
	ct, err := v.ValidateItem(in)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if ct != model.ContactEmail {
		t.Fatalf("expected email contact type, got %s", ct)
	}
}

func TestCanTransition(t *testing.T) {
	valid := []struct{ from, to model.ItemStatus }{
		{model.StatusPending, model.StatusMatched},
		{model.StatusPending, model.StatusClosed},
		{model.StatusMatched, model.StatusVerified},
		{model.StatusMatched, model.StatusClosed},
		{model.StatusVerified, model.StatusReturned},
		{model.StatusVerified, model.StatusClosed},
	}
	for _, c := range valid {
		if !model.CanTransition(c.from, c.to) {
			t.Fatalf("expected %s -> %s to be valid", c.from, c.to)
		}
	}
	invalid := []struct{ from, to model.ItemStatus }{
		{model.StatusPending, model.StatusReturned},
		{model.StatusMatched, model.StatusReturned},
		{model.StatusReturned, model.StatusClosed},
		{model.StatusClosed, model.StatusMatched},
	}
	for _, c := range invalid {
		if model.CanTransition(c.from, c.to) {
			t.Fatalf("expected %s -> %s to be invalid", c.from, c.to)
		}
	}
}

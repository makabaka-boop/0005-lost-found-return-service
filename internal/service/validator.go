package service

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"lostfound/internal/model"
)

var (
	phoneRe = regexp.MustCompile(`^1[3-9]\d{9}$`)
	emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
)

// ItemInput 发布物品入参。
type ItemInput struct {
	Type        model.ItemType `json:"type"`
	Title       string         `json:"title"`
	Category    string         `json:"category"`
	Location    string         `json:"location"`
	OccurredAt  string         `json:"occurred_at"`
	Contact     string         `json:"contact"`
	Description string         `json:"description"`
}

// Validator 负责物品入参字段校验。
type Validator struct{}

// ValidateItem 校验并返回校验后的字段结果；错误按字段定位。
func (v *Validator) ValidateItem(in ItemInput) (model.ContactType, *model.AppError) {
	if in.Type != model.ItemTypeLost && in.Type != model.ItemTypeFound {
		return "", model.BadRequest("invalid_type", "type must be LOST or FOUND", "type", nil)
	}

	n := utf8.RuneCountInString(strings.TrimSpace(in.Title))
	if n < 1 || n > 200 {
		return "", model.BadRequest("invalid_title", "title length must be 1~200 characters", "title", nil)
	}

	if !contains(model.Categories, in.Category) {
		return "", model.BadRequest("invalid_category", "category must be one of the preset enums", "category", nil)
	}

	if strings.TrimSpace(in.Location) == "" {
		return "", model.BadRequest("invalid_location", "location must not be empty", "location", nil)
	}

	occurredAt, err := time.Parse(time.RFC3339, in.OccurredAt)
	if err != nil {
		return "", model.BadRequest("invalid_occurred_at", "occurred_at must be RFC3339", "occurred_at", nil)
	}
	if occurredAt.After(time.Now()) {
		return "", model.BadRequest("invalid_occurred_at", "occurred_at must not be in the future", "occurred_at", nil)
	}

	ct, ok := v.ValidateContact(in.Contact)
	if !ok {
		return "", model.BadRequest("invalid_contact", "contact must be a valid phone or email", "contact", nil)
	}
	return ct, nil
}

// ValidateContact 判断联系方式类型并返回；不合法返回 false。
func (v *Validator) ValidateContact(contact string) (model.ContactType, bool) {
	contact = strings.TrimSpace(contact)
	if phoneRe.MatchString(contact) {
		return model.ContactPhone, true
	}
	if emailRe.MatchString(contact) {
		return model.ContactEmail, true
	}
	return "", false
}

// contains 判断字符串是否在列表中。
func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

package model

import "time"

// ItemType 物品类型。
type ItemType string

const (
	ItemTypeLost  ItemType = "LOST"
	ItemTypeFound ItemType = "FOUND"
)

// ItemStatus 物品状态机。
type ItemStatus string

const (
	StatusPending  ItemStatus = "PENDING"
	StatusMatched  ItemStatus = "MATCHED"
	StatusVerified ItemStatus = "VERIFIED"
	StatusReturned ItemStatus = "RETURNED"
	StatusClosed   ItemStatus = "CLOSED"
)

// ContactType 联系方式类型。
type ContactType string

const (
	ContactPhone ContactType = "PHONE"
	ContactEmail ContactType = "EMAIL"
)

// Categories 预设类别枚举。
var Categories = []string{
	"证件", "电子产品", "箱包", "衣物", "书籍", "钥匙", "钱包", "其他",
}

// Item 对应 items 表。
type Item struct {
	ID          int64       `json:"id"`
	Type        ItemType    `json:"type"`
	Title       string      `json:"title"`
	Category    string      `json:"category"`
	Location    string      `json:"location"`
	OccurredAt  time.Time   `json:"occurred_at"`
	Contact     string      `json:"contact"`
	ContactType ContactType `json:"contact_type"`
	Description string      `json:"description"`
	Status      ItemStatus  `json:"status"`
	PublisherID int64       `json:"publisher_id"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// AllowedTransitions 合法状态流转：源状态 -> 允许的目标状态集合。
var AllowedTransitions = map[ItemStatus]map[ItemStatus]bool{
	StatusPending:  {StatusMatched: true, StatusClosed: true},
	StatusMatched:  {StatusVerified: true, StatusClosed: true},
	StatusVerified: {StatusReturned: true, StatusClosed: true},
	StatusReturned: {},
	StatusClosed:   {},
}

// CanTransition 判断 from -> to 是否合法。
func CanTransition(from, to ItemStatus) bool {
	allowed, ok := AllowedTransitions[from]
	if !ok {
		return false
	}
	return allowed[to]
}

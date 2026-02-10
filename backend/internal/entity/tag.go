package entity

import "time"

// TagType representa o tipo de tag (INCOME ou EXPENSE)
type TagType string

const (
	TagTypeIncome  TagType = "INCOME"
	TagTypeExpense TagType = "EXPENSE"
)

// Tag representa uma categoria para entradas ou despesas
type Tag struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Type      TagType   `json:"type"`
	Color     string    `json:"color"` // Hex color code
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate valida os dados da tag
func (t *Tag) Validate() error {
	if t.Name == "" {
		return ErrInvalidTagName
	}

	if t.Type != TagTypeIncome && t.Type != TagTypeExpense {
		return ErrInvalidTagType
	}

	// Validação simples de cor hex
	if t.Color != "" && len(t.Color) != 7 {
		return ErrInvalidColor
	}

	return nil
}

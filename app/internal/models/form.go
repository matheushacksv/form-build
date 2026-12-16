package models

import "time"

type Form struct {
	ID          string     `json:"id"`
	OwnerID     string     `json:"owner_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Fields      []Field    `json:"fields"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

const (
	FormDraft     = "draft"
	FormPublished = "published"
	FormClosed    = "closed"
)

// PublicForm is the view of a published form served without authentication.
type PublicForm struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Fields      []Field `json:"fields"`
}

// FormSummary is the list view of a form, without its fields.
type FormSummary struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	FieldCount    int       `json:"field_count"`
	Status        string    `json:"status"`
	ResponseCount int       `json:"response_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type FieldType string

const (
	FieldShortText      FieldType = "short_text"
	FieldLongText       FieldType = "long_text"
	FieldEmail          FieldType = "email"
	FieldNumber         FieldType = "number"
	FieldDate           FieldType = "date" // answers and condition values use YYYY-MM-DD
	FieldSingleChoice   FieldType = "single_choice"
	FieldMultipleChoice FieldType = "multiple_choice"
	FieldCheckbox       FieldType = "checkbox" // single yes/no box
)

// Field is one question of a form. Fields are rendered in slice order.
type Field struct {
	// ID is chosen by the form author and identifies the field in conditions
	// and answers. Must be unique within the form.
	ID          string    `json:"id"`
	Type        FieldType `json:"type"`
	Label       string    `json:"label"`
	Description string    `json:"description,omitempty"`
	Placeholder string    `json:"placeholder,omitempty"`
	Required    bool      `json:"required"`

	// Options is used only by single_choice and multiple_choice.
	Options []Option `json:"options,omitempty"`

	// Text length limits (short_text, long_text, email).
	MinLength *int `json:"min_length,omitempty"`
	MaxLength *int `json:"max_length,omitempty"`

	// Value limits (number).
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`

	// Condition, when set, makes the field visible only if it evaluates true.
	// A hidden field is never required.
	Condition *Condition `json:"condition,omitempty"`
}

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type Logic string

const (
	LogicAll Logic = "all" // every rule must match (AND)
	LogicAny Logic = "any" // at least one rule must match (OR)
)

type Condition struct {
	Logic Logic  `json:"logic"`
	Rules []Rule `json:"rules"`
}

type Operator string

const (
	OpEquals      Operator = "equals"
	OpNotEquals   Operator = "not_equals"
	OpContains    Operator = "contains"
	OpNotContains Operator = "not_contains"
	OpGreaterThan Operator = "greater_than"
	OpLessThan    Operator = "less_than"
	OpIsEmpty     Operator = "is_empty"
	OpIsNotEmpty  Operator = "is_not_empty"
)

// Rule compares the answer of another field (which must come earlier in the
// form) against Value. Value is omitted for is_empty / is_not_empty.
type Rule struct {
	Field    string   `json:"field"`
	Operator Operator `json:"operator"`
	Value    any      `json:"value,omitempty"`
}

package models

import "time"

// Form is the owner's view. Title, Description and Fields are the editable working
// copy; respondents see the frozen FormVersion number PublishedVersion.
type Form struct {
	ID string `json:"id"`
	// OwnerID is who created the form (nil once they leave the company).
	OwnerID *string `json:"owner_id"`
	// CompanyID is the team that owns the form: every member can open it.
	CompanyID string `json:"company_id"`
	// VariantOf is set on the hidden form that holds version B of an A/B test: the form
	// under test. Such a form is only edited, never listed, published or duplicated.
	VariantOf   *string `json:"variant_of"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Fields      []Field `json:"fields"`
	Ending      Ending  `json:"ending"`
	// Design and conditional endings (see theme.go, settings.go, ending_variants.go).
	Theme       Theme           `json:"theme"`
	Welcome     Welcome         `json:"welcome"`
	Settings    Settings        `json:"settings"`
	Endings     []EndingVariant `json:"endings"`
	Status      string          `json:"status"`
	PublishedAt *time.Time      `json:"published_at"`
	// PublishedVersion is the latest published version; nil if never published.
	PublishedVersion *int `json:"published_version"`
	// HasUnpublishedChanges reports whether the working copy differs from PublishedVersion.
	HasUnpublishedChanges bool `json:"has_unpublished_changes"`
	// Problems lists what must be fixed before publishing (see ValidateForm).
	// Drafts can be saved with problems so the editor can autosave.
	Problems  []string  `json:"problems"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CheckProblems fills Problems from the working copy.
func (f *Form) CheckProblems() {
	f.Problems = ValidateForm(f.Title, f.Fields)
	f.Problems = append(f.Problems, ValidateEnding(f.Ending, f.Settings.Scoring)...)
	f.Problems = append(f.Problems, ValidateTheme(f.Theme)...)
	f.Problems = append(f.Problems, ValidateWelcome(f.Welcome)...)
	f.Problems = append(f.Problems, ValidateSettings(f.Settings)...)
	f.Problems = append(f.Problems, ValidateEndingVariants(f.Endings, f.Fields, f.Settings)...)
	if f.Problems == nil {
		f.Problems = []string{}
	}
}

// FormVersion is an immutable snapshot taken when the form is published.
type FormVersion struct {
	ID            string          `json:"-"`
	FormID        string          `json:"form_id"`
	Version       int             `json:"version"`
	Title         string          `json:"title"`
	Description   string          `json:"description"`
	Fields        []Field         `json:"fields"`
	Ending        Ending          `json:"ending"`
	Theme         Theme           `json:"theme"`
	Welcome       Welcome         `json:"welcome"`
	Settings      Settings        `json:"settings"`
	Endings       []EndingVariant `json:"endings"`
	PublishedAt   time.Time       `json:"published_at"`
	ResponseCount int             `json:"response_count"`
	// VariantB marks a version that was version B of an A/B test.
	VariantB bool `json:"variant_b"`
}

const (
	FormDraft     = "draft"
	FormPublished = "published"
	FormClosed    = "closed"
)

// PublicForm is the view of a published form served without authentication.
type PublicForm struct {
	ID          string          `json:"id"`
	Version     int             `json:"version"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Fields      []Field         `json:"fields"`
	Ending      Ending          `json:"ending"`
	Theme       Theme           `json:"theme"`
	Welcome     Welcome         `json:"welcome"`
	Settings    Settings        `json:"settings"`
	Endings     []EndingVariant `json:"endings"`
	// MetaPixelID is set when the form has an active Meta Ads integration: the page
	// loads the Pixel and fires the conversion with the same event_id as the API.
	MetaPixelID string `json:"meta_pixel_id,omitempty"`
	// MetaEventName is the standard event both the Pixel and the API send (same name
	// and event_id, so Meta deduplicates them).
	MetaEventName string `json:"meta_event_name,omitempty"`
	// Experiment is set while an A/B test runs.
	Experiment *PublicExperiment `json:"experiment,omitempty"`
}

// FormSummary is the list view of a form, without its fields.
type FormSummary struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	FieldCount    int    `json:"field_count"`
	Status        string `json:"status"`
	ResponseCount int    `json:"response_count"`
	// CreatedBy is the creator's name ("" when they left the company).
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FieldType string

const (
	FieldShortText      FieldType = "short_text"
	FieldLongText       FieldType = "long_text"
	FieldEmail          FieldType = "email"
	FieldPhone          FieldType = "phone" // answers use E.164: "+" country code and number, digits only
	FieldNumber         FieldType = "number"
	FieldDate           FieldType = "date" // answers and condition values use YYYY-MM-DD
	FieldSingleChoice   FieldType = "single_choice"
	FieldMultipleChoice FieldType = "multiple_choice"
	FieldCheckbox       FieldType = "checkbox" // single yes/no box
	FieldHidden         FieldType = "hidden"   // never shown; value comes from the page URL query string

	// FieldPage is not a question: it starts a new page (step) of a multi-page
	// form. Label/Description are the page title and intro; Condition decides
	// whether the whole page is shown. Questions before the first page marker
	// form an implicit first page.
	FieldPage FieldType = "page"

	// FieldBlock is not a question: it shows Field.Block between questions and only
	// accepts an id, the block and a condition.
	FieldBlock FieldType = "block"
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

	// DefaultCountry (phone only) is the ISO 3166-1 alpha-2 code preselected in the
	// country picker, e.g. "BR". Empty means the app default.
	DefaultCountry string `json:"default_country,omitempty"`

	// Value limits (number).
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`

	// Display (number only) is how the number is picked: "" (typed), "stars", "nps",
	// "faces" or "slider". Min and Max are required with it. The answer stays a number.
	Display string `json:"display,omitempty"`
	// Slider only: distance between values and the text around the value ("R$ ").
	Step   *float64 `json:"step,omitempty"`
	Prefix string   `json:"prefix,omitempty"`
	Suffix string   `json:"suffix,omitempty"`

	// Block is the content of a FieldBlock.
	Block *Block `json:"block,omitempty"`

	// Effect plays when a stage opens (FieldPage only).
	Effect *Effect `json:"effect,omitempty"`

	// Condition, when set, makes the field visible only if it evaluates true.
	// A hidden field is never required.
	Condition *Condition `json:"condition,omitempty"`
}

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
	// Shown on the choice card: a picture (http(s) link or "/files/<id>") or an emoji.
	ImageURL string `json:"image_url,omitempty"`
	Icon     string `json:"icon,omitempty"`
	// Effect plays when the option is picked; Reaction (single_choice only) is a short
	// message shown before moving on.
	Effect   *Effect `json:"effect,omitempty"`
	Reaction string  `json:"reaction,omitempty"`
	// Points added to the lead score when picked (Settings.Scoring).
	Points int `json:"points,omitempty"`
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

// MaxTitleLen is the title limit in characters (see formRequest in handlers).
const MaxTitleLen = 200

// DuplicateTitle names the copy of a form: "Cópia de <title>", cut to MaxTitleLen characters.
func DuplicateTitle(title string) string {
	r := []rune("Cópia de " + title)
	if len(r) > MaxTitleLen {
		r = r[:MaxTitleLen]
	}
	return string(r)
}

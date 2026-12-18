package models

import (
	"fmt"
	"slices"
	"strings"
)

// BlockKind is what a content block shows.
type BlockKind string

const (
	BlockText        BlockKind = "text"
	BlockMedia       BlockKind = "media"
	BlockTestimonial BlockKind = "testimonial"
	BlockStats       BlockKind = "stats"
	BlockBenefits    BlockKind = "benefits"
	BlockFAQ         BlockKind = "faq"
	BlockLoading     BlockKind = "loading"
	BlockResult      BlockKind = "result"
	BlockCalculator  BlockKind = "calculator"
	BlockGift        BlockKind = "gift"
)

// Block is content shown between questions (Field.Block, type "block"). Which
// properties each kind uses is listed in web/src/lib/blocks.ts (BLOCK_PROPS).
// Texts are plain; Title, Text and Items accept {field_id} placeholders.
type Block struct {
	Kind       BlockKind   `json:"kind"`
	Title      string      `json:"title,omitempty"`
	Text       string      `json:"text,omitempty"`
	Highlight  bool        `json:"highlight,omitempty"`
	ImageURL   string      `json:"image_url,omitempty"` // http(s) link or "/files/<id>"
	VideoURL   string      `json:"video_url,omitempty"` // same rule as Ending.VideoURL
	Author     string      `json:"author,omitempty"`
	AuthorRole string      `json:"author_role,omitempty"`
	Stars      int         `json:"stars,omitempty"` // testimonial: 1 to 5, 0 hides them
	Items      []BlockItem `json:"items,omitempty"`
	Seconds    int         `json:"seconds,omitempty"` // loading: 2 to 10, 0 means the default
	Calc       *Calc       `json:"calc,omitempty"`    // calculator
	Prefix     string      `json:"prefix,omitempty"`  // calculator: text around the number
	Suffix     string      `json:"suffix,omitempty"`
	Play       string      `json:"play,omitempty"` // gift: "scratch" (default) or "wheel"
}

// Calc starts from the answer of a number question and applies Steps in order.
type Calc struct {
	Field string     `json:"field"`
	Steps []CalcStep `json:"steps,omitempty"`
}

// CalcStep uses either a fixed Value or the answer of another number question.
type CalcStep struct {
	Op    string   `json:"op"` // "multiply", "divide", "add", "subtract" or "percent"
	Value *float64 `json:"value,omitempty"`
	Field string   `json:"field,omitempty"`
}

// BlockItem is one number, benefit, question or loading phrase of a block.
type BlockItem struct {
	Title string `json:"title"`
	Text  string `json:"text,omitempty"`
}

var blockProps = map[BlockKind][]string{
	BlockText: {"title", "text", "highlight"}, BlockMedia: {"title", "text", "image_url", "video_url"},
	BlockTestimonial: {"text", "author", "author_role", "stars", "image_url"}, BlockStats: {"title", "items"},
	BlockBenefits: {"title", "items"}, BlockFAQ: {"title", "items"}, BlockLoading: {"title", "items", "seconds"},
	BlockResult: {"title", "text", "image_url"}, BlockCalculator: {"title", "text", "calc", "prefix", "suffix"},
	BlockGift: {"title", "text", "play"},
}

func validateBlock(b *Block, p string, earlier map[string]*Field, add func(string, string, ...any)) {
	props, known := blockProps[b.Kind]
	if !known {
		add(p+".kind", "unknown kind %q", b.Kind)
		return
	}
	used := func(name string) bool { return slices.Contains(props, name) }
	for _, prop := range []string{"title", "text", "highlight", "image_url", "video_url", "author", "author_role", "stars", "items", "seconds", "calc", "prefix", "suffix", "play"} {
		present := false
		switch prop {
		case "title":
			present = b.Title != ""
		case "text":
			present = b.Text != ""
		case "highlight":
			present = b.Highlight
		case "image_url":
			present = b.ImageURL != ""
		case "video_url":
			present = b.VideoURL != ""
		case "author":
			present = b.Author != ""
		case "author_role":
			present = b.AuthorRole != ""
		case "stars":
			present = b.Stars != 0
		case "items":
			present = b.Items != nil
		case "seconds":
			present = b.Seconds != 0
		case "calc":
			present = b.Calc != nil
		case "prefix":
			present = b.Prefix != ""
		case "suffix":
			present = b.Suffix != ""
		case "play":
			present = b.Play != ""
		}
		if present && !used(prop) {
			add(p+"."+prop, "not used by %s", b.Kind)
		}
	}
	checkLen := func(field, value string, max int) {
		if used(field) && len([]rune(value)) > max {
			add(p+"."+field, "must be at most %d characters", max)
		}
	}
	checkLen("title", b.Title, 200)
	checkLen("text", b.Text, 5000)
	checkLen("author", b.Author, 120)
	checkLen("author_role", b.AuthorRole, 120)
	if used("image_url") {
		for _, problem := range validateImageURL(b.ImageURL) {
			add(p+".image_url", "%s", problem)
		}
	}
	if used("video_url") {
		for _, problem := range validateVideoURL(b.VideoURL) {
			add(p+".video_url", "%s", problem)
		}
	}
	if used("stars") && (b.Stars < 0 || b.Stars > 5) {
		add(p+".stars", "must be between 0 and 5")
	}
	if used("seconds") && b.Seconds != 0 && (b.Seconds < 2 || b.Seconds > 10) {
		add(p+".seconds", "must be between 2 and 10")
	}
	if used("items") {
		if len(b.Items) > 12 {
			add(p+".items", "at most 12 items allowed")
		}
		for i, item := range b.Items {
			ip := fmt.Sprintf("%s.items[%d]", p, i)
			if len([]rune(item.Title)) > 200 {
				add(ip+".title", "must be at most 200 characters")
			}
			if len([]rune(item.Text)) > 2000 {
				add(ip+".text", "must be at most 2000 characters")
			}
			if strings.TrimSpace(item.Title) == "" {
				add(ip+".title", "is required")
			}
			if b.Kind == BlockFAQ && strings.TrimSpace(item.Text) == "" {
				add(ip+".text", "is required")
			}
		}
	}
	switch b.Kind {
	case BlockText, BlockResult:
		if strings.TrimSpace(b.Title) == "" && strings.TrimSpace(b.Text) == "" {
			add(p+".text", "is required")
		}
	case BlockMedia:
		if b.ImageURL == "" && b.VideoURL == "" {
			add(p+".image_url", "is required")
		}
	case BlockTestimonial:
		if strings.TrimSpace(b.Text) == "" {
			add(p+".text", "is required")
		}
	case BlockStats, BlockBenefits, BlockFAQ, BlockLoading:
		if len(b.Items) == 0 {
			add(p+".items", "is required")
		}
	case BlockCalculator:
		if b.Calc == nil {
			add(p+".calc", "is required")
		} else {
			validateCalc(b.Calc, p+".calc", earlier, add)
		}
		if len([]rune(b.Prefix)) > 12 {
			add(p+".prefix", "must be at most 12 characters")
		}
		if len([]rune(b.Suffix)) > 30 {
			add(p+".suffix", "must be at most 30 characters")
		}
	case BlockGift:
		if strings.TrimSpace(b.Text) == "" {
			add(p+".text", "is required")
		}
		if b.Play != "" && b.Play != "scratch" && b.Play != "wheel" {
			add(p+".play", "must be scratch or wheel")
		}
	}
}

func validateCalc(c *Calc, p string, earlier map[string]*Field, add func(string, string, ...any)) {
	validateCalcField := func(id, path string) {
		f := earlier[id]
		if id == "" || f == nil || f.Type != FieldNumber {
			add(path, "must be a number question defined before this one")
		}
	}
	validateCalcField(c.Field, p+".field")
	if len(c.Steps) > 6 {
		add(p+".steps", "at most 6 steps allowed")
	}
	for i, s := range c.Steps {
		sp := fmt.Sprintf("%s.steps[%d]", p, i)
		switch s.Op {
		case "multiply", "divide", "add", "subtract", "percent":
		default:
			add(sp+".op", "unknown operation %q", s.Op)
		}
		hasValue, hasField := s.Value != nil, s.Field != ""
		if hasValue == hasField {
			add(sp, "needs a value or a question")
		}
		if hasField {
			validateCalcField(s.Field, sp+".field")
		}
		if s.Op == "divide" && hasValue && *s.Value == 0 {
			add(sp+".value", "must not be zero")
		}
	}
}

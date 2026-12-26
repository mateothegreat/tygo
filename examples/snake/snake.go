package snake

// Example package exercising `flavor: "snake"`. Untagged exported fields are
// converted to snake_case, while `json` and `yaml` tag names are kept verbatim.

// Base is embedded (without tags) to show how embedded fields are named.
type Base struct {
	CreatedAt int64
	UpdatedAt int64
}

// Meta is embedded by pointer to exercise StarExpr in embedded fields.
type Meta struct {
	RequestID string
}

// Pair is a generic struct; its field names are converted like any other.
type Pair[KeyType any, ValueType any] struct {
	Key   KeyType
	Value ValueType
}

// Edge cases for field naming.
type Edge struct {
	// Simple camel case
	UserName string

	// Acronyms at the start, middle and end of a name
	UserID         string
	HTTPServer     string
	XMLHttpRequest string
	URL            string
	ID             string
	ParseURLString string

	// All-caps and single-letter names
	A   string
	ABC string

	// Digits in various positions
	Field2Name string
	V2API      string
	// Known limitation: an acronym directly followed by a mixed-case word splits
	// after the acronym, so this becomes i_pv4_addr rather than ipv4_addr.
	IPv4Addr   string
	Base64Data string
	Int64ID    string

	// Underscores already present in the Go name are kept as word separators
	Foo_Bar string
	Foo_ID  string

	// Multiple names declared in a single field declaration
	Start, End int

	// Go keywords-ish and TypeScript-reserved-looking names
	Type    string
	Class   string
	Default string

	// Unexported fields are never emitted
	unexportedField string
	URLCache        string

	// Blank field names are never emitted
	_ int

	// json tag overrides the name, snake_case is not applied
	CustomJSONName string `json:"customJSONName"`

	// json tag with an explicit snake_case name stays the same
	AlreadySnake string `json:"already_snake"`

	// json "-" removes the field entirely
	SkippedJSON string `json:"-"`

	// json tag with an empty name falls back to the snake_case of the Go name
	EmptyJSONName string `json:",omitempty"`

	// yaml tag is used when no json tag is present
	YAMLOverride string `yaml:"yaml_custom_name"`

	// yaml "-" removes the field entirely
	SkippedYAML string `yaml:"-"`

	// json tag wins over yaml tag when both are present
	BothTags string `json:"json_wins" yaml:"yaml_loses"`

	// Optional fields via omitempty and pointers
	OptionalString  *string `json:"optional_string"`
	OmitEmptyNumber int     `json:",omitempty"`
	Nickname        string  `json:"nickname,omitempty"`

	// Tstype options combined with snake_case names
	ReadonlyField string  `json:",readonly" tstype:",readonly"`
	RequiredPtr   *string `tstype:",required"`

	// Nested anonymous struct and collections of snake_cased structs
	Settings struct {
		DarkMode  bool
		FontSize  int
		LastLogin string `json:"last_login"`
	}
	Items      []Item
	ItemsByKey map[string]Item
	Pairs      []Pair[string, Item]

	// Embedded structs without tags are named after their type, in snake_case
	Base
	*Meta

	// Generic field types
	PairField Pair[UserKey, int]
}

// Item shows a nested struct with a mix of names.
type Item struct {
	ItemID      int64
	ItemName    string
	ItemURL     string `json:"item_url"`
	Price_USD   float64
	IsAvailable bool
	Tags        []string
}

// UserKey is used as a generic type argument.
type UserKey string

package camelcase

import (
	"time"

	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type RecipeCategory string

const (
	RecipeCategoryMains     RecipeCategory = "MAINS"
	RecipeCategorySoups     RecipeCategory = "SOUPS"
	RecipeCategoryPasta     RecipeCategory = "PASTA"
	RecipeCategorySides     RecipeCategory = "SIDES"
	RecipeCategoryBreakfast RecipeCategory = "BREAKFAST"
	RecipeCategoryDesserts  RecipeCategory = "DESSERTS"
)

func (r RecipeCategory) Valid() bool {
	switch r {
	case RecipeCategoryMains, RecipeCategorySoups, RecipeCategoryPasta,
		RecipeCategorySides, RecipeCategoryBreakfast, RecipeCategoryDesserts:
		return true
	}
	return false
}

type RecipeDifficulty string

const (
	RecipeDifficultyEasy     RecipeDifficulty = "EASY"
	RecipeDifficultyMedium   RecipeDifficulty = "MEDIUM"
	RecipeDifficultyAdvanced RecipeDifficulty = "ADVANCED"
)

func (r RecipeDifficulty) Valid() bool {
	switch r {
	case RecipeDifficultyEasy, RecipeDifficultyMedium, RecipeDifficultyAdvanced:
		return true
	}
	return false
}

type RecipeStatus string

const (
	RecipeStatusDraft     RecipeStatus = "DRAFT"
	RecipeStatusPublished RecipeStatus = "PUBLISHED"
	RecipeStatusHidden    RecipeStatus = "HIDDEN"
)

func (r RecipeStatus) Valid() bool {
	switch r {
	case RecipeStatusDraft, RecipeStatusPublished, RecipeStatusHidden:
		return true
	}
	return false
}

var RecipeStatusTransitions = map[RecipeStatus][]RecipeStatus{
	RecipeStatusDraft:     {RecipeStatusPublished, RecipeStatusHidden},
	RecipeStatusPublished: {RecipeStatusDraft, RecipeStatusHidden},
	RecipeStatusHidden:    {RecipeStatusDraft, RecipeStatusPublished},
}

func (r RecipeStatus) CanTransition(to RecipeStatus) bool {
	allowed, ok := RecipeStatusTransitions[r]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == to {
			return true
		}
	}
	return false
}

type Recipe struct {
	ID               string           `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"`
	Slug             string           `gorm:"uniqueIndex;column:slug;type:varchar(255);not null" json:"slug"`
	Title            string           `gorm:"column:title;type:varchar(255);not null" json:"title"`
	Summary          string           `gorm:"column:summary;type:text" json:"summary"`
	Category         RecipeCategory   `gorm:"index;column:category;type:varchar(32);not null" json:"category"`
	Difficulty       RecipeDifficulty `gorm:"index;column:difficulty;type:varchar(32);not null" json:"difficulty"`
	DifficultyID     *string          `gorm:"index;column:difficulty_id;type:varchar(255)" json:"difficulty_id,omitempty"`
	DifficultyRecord *Difficulty      `gorm:"foreignKey:DifficultyID;references:ID" json:"difficulty_record,omitempty"`
	PrepMinutes      int64            `gorm:"column:prep_minutes;type:bigint" json:"prep_minutes"`
	CookMinutes      int64            `gorm:"column:cook_minutes;type:bigint" json:"cook_minutes"`
	Servings         int64            `gorm:"column:servings;type:bigint" json:"servings"`
	Image            string           `gorm:"column:image;type:varchar(500)" json:"image"`
	Images           []string         `gorm:"column:images;type:jsonb;serializer:json" json:"images"`
	Status           RecipeStatus     `gorm:"index;column:status;type:varchar(32);not null" json:"status"`
	Created          time.Time        `gorm:"autoCreateTime;column:created;type:timestamptz" json:"created"`
	Updated          time.Time        `gorm:"autoUpdateTime;column:updated;type:timestamptz" json:"updated"`

	// Artwork names the illustrated card shown when the recipe has no Image.
	Artwork            string                   `gorm:"column:artwork;type:varchar(32)" json:"artwork"`
	MealTypes          []string                 `gorm:"column:meal_types;type:jsonb;serializer:json" json:"meal_types"`
	Dietary            []string                 `gorm:"column:dietary;type:jsonb;serializer:json" json:"dietary"`
	DietaryRecords     []Dietary                `gorm:"many2many:recipe_dietary;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"dietary_records,omitempty"`
	Techniques         []string                 `gorm:"column:techniques;type:jsonb;serializer:json" json:"techniques"`
	MakeAhead          string                   `gorm:"column:make_ahead;type:text" json:"make_ahead"`
	PausePoints        string                   `gorm:"column:pause_points;type:text" json:"pause_points"`
	Substitutions      []RecipeSubstitution     `gorm:"column:substitutions;type:jsonb;serializer:json" json:"substitutions"`
	TechniqueHighlight RecipeTechniqueHighlight `gorm:"column:technique_highlight;type:jsonb;serializer:json" json:"technique_highlight"`
	Troubleshooting    []string                 `gorm:"column:troubleshooting;type:jsonb;serializer:json" json:"troubleshooting"`
	CreatorNote        string                   `gorm:"column:creator_note;type:text" json:"creator_note"`
	// Notes holds optional rich-text cooking tips, storage advice, or serving notes shown on the recipe page.
	Notes string `gorm:"column:notes;type:text" json:"notes"`
	// Source records the internal origin or reference for a recipe (admin-only, never shown publicly).
	Source string `gorm:"column:source;type:text" json:"source"`
	// Rating and Comments are the featured reader reviews published with the recipe.
	Rating   float64         `gorm:"column:rating;type:double precision" json:"rating"`
	Comments []RecipeComment `gorm:"column:comments;type:jsonb;serializer:json" json:"comments"`

	AuthorID    *string          `gorm:"index;column:author_id;type:varchar(255)" json:"author_id,omitempty"`
	Author      *User            `gorm:"foreignKey:AuthorID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"author,omitempty"`
	Ingredients []Ingredient     `gorm:"foreignKey:RecipeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"ingredients,omitempty"`
	Steps       []Step           `gorm:"foreignKey:RecipeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"steps,omitempty"`
	Tags        []Tag            `gorm:"many2many:recipe_tags;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"tags"`
	Nutrition   *RecipeNutrition `gorm:"-" json:"nutrition,omitempty"`
}

type RecipeSubstitution struct {
	Ingredient  string `json:"ingredient"`
	Alternative string `json:"alternative"`
	Impact      string `json:"impact"`
	WhenToUse   string `json:"when_to_use"`
}

type RecipeTechniqueHighlight struct {
	Name       string `json:"name"`
	WhyItWorks string `json:"why_it_works"`
}

type RecipeComment struct {
	ID      string          `json:"id"`
	Author  string          `json:"author"`
	Rating  float64         `json:"rating,omitempty"`
	Date    string          `json:"date"`
	Text    string          `json:"text"`
	Replies []RecipeComment `json:"replies,omitempty"`
}

func (Recipe) TableName() string { return "recipes" }

func (r *Recipe) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = cuid.New()
	}
	if r.Status == "" {
		r.Status = RecipeStatusDraft
	}
	return nil
}

// AfterFind turns lists stored as NULL into empty lists, so JSON clients always get arrays.
func (r *Recipe) AfterFind(tx *gorm.DB) error {
	r.Images = emptyIfNil(r.Images)
	r.MealTypes = emptyIfNil(r.MealTypes)
	r.Dietary = emptyIfNil(r.Dietary)
	r.Techniques = emptyIfNil(r.Techniques)
	r.Substitutions = emptyIfNil(r.Substitutions)
	r.Troubleshooting = emptyIfNil(r.Troubleshooting)
	r.Comments = emptyIfNil(r.Comments)
	r.Tags = emptyIfNil(r.Tags)
	return nil
}

func emptyIfNil[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

package db

import "time"

// Recipe represents a full recipe record.
type Recipe struct {
	ID               int64      `json:"id"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	Instructions     string     `json:"instructions"`
	DoughballWarmPct float64    `json:"doughballWarmPct"`
	DoughballColdPct float64    `json:"doughballColdPct"`
	Author           string     `json:"author"`
	ImageData        string     `json:"imageData"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	ArchivedAt       *time.Time `json:"archivedAt"` // nil = active
}

// RecipeSummary is a lightweight record used for the sidebar list.
type RecipeSummary struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	ArchivedAt  *time.Time `json:"archivedAt"`
	HasImage    bool       `json:"hasImage"`
}

// Ingredient represents a single ingredient row.
type Ingredient struct {
	ID        int64   `json:"id"`
	RecipeID  int64   `json:"recipeId"`
	Name      string  `json:"name"`
	Value     float64 `json:"value"`
	Unit      string  `json:"unit"`
	InputType string  `json:"inputType"` // "percentage" | "weight" | "perpart"
	IsFlour   bool    `json:"isFlour"`
	SortOrder int     `json:"sortOrder"`
}

// RecipeWithIngredients bundles a Recipe with its Ingredient slice.
type RecipeWithIngredients struct {
	Recipe
	Ingredients []Ingredient `json:"ingredients"`
}

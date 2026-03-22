package recipe

import (
	"database/sql"
	"fmt"
	"time"

	"blorboBaker/internal/db"
)

// Service handles all recipe CRUD operations.
type Service struct{ db *db.DB }

// NewService creates a new Service backed by the given DB.
func NewService(database *db.DB) *Service { return &Service{db: database} }

// IngredientInput is the ingredient payload sent from the frontend.
type IngredientInput struct {
	Name      string  `json:"name"`
	Value     float64 `json:"value"`
	Unit      string  `json:"unit"`
	InputType string  `json:"inputType"`
	IsFlour   bool    `json:"isFlour"`
	SortOrder int     `json:"sortOrder"`
}

// CreateRequest is the payload for creating a new recipe.
type CreateRequest struct {
	Title            string            `json:"title"`
	Description      string            `json:"description"`
	Instructions     string            `json:"instructions"`
	DoughballWarmPct float64           `json:"doughballWarmPct"`
	DoughballColdPct float64           `json:"doughballColdPct"`
	Author           string            `json:"author"`
	ImageData        string            `json:"imageData"`
	Ingredients      []IngredientInput `json:"ingredients"`
}

// UpdateRequest reuses the same fields as CreateRequest.
type UpdateRequest = CreateRequest

// ListRecipes returns all active (non-archived) recipes as lightweight summaries.
func (s *Service) ListRecipes() ([]db.RecipeSummary, error) {
	rows, err := s.db.Query(`
		SELECT id, title, description, updated_at, archived_at, (image_data != '') as has_image
		FROM recipes
		WHERE archived_at IS NULL
		ORDER BY updated_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSummaries(rows)
}

// ListArchivedRecipes returns all archived recipes as lightweight summaries.
func (s *Service) ListArchivedRecipes() ([]db.RecipeSummary, error) {
	rows, err := s.db.Query(`
		SELECT id, title, description, updated_at, archived_at, (image_data != '') as has_image
		FROM recipes
		WHERE archived_at IS NOT NULL
		ORDER BY updated_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSummaries(rows)
}

func scanSummaries(rows *sql.Rows) ([]db.RecipeSummary, error) {
	var list []db.RecipeSummary
	for rows.Next() {
		var r db.RecipeSummary
		if err := rows.Scan(&r.ID, &r.Title, &r.Description, &r.UpdatedAt, &r.ArchivedAt, &r.HasImage); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

// GetRecipe returns the full recipe plus its ingredients (works for archived too).
func (s *Service) GetRecipe(id int64) (*db.RecipeWithIngredients, error) {
	r := &db.RecipeWithIngredients{}
	err := s.db.QueryRow(`
		SELECT id, title, description, instructions,
		       doughball_warm_pct, doughball_cold_pct,
		       author, image_data,
		       created_at, updated_at, archived_at
		FROM recipes WHERE id = ?
	`, id).Scan(
		&r.ID, &r.Title, &r.Description, &r.Instructions,
		&r.DoughballWarmPct, &r.DoughballColdPct,
		&r.Author, &r.ImageData,
		&r.CreatedAt, &r.UpdatedAt, &r.ArchivedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("recipe %d not found", id)
	}
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(`
		SELECT id, recipe_id, name, value, unit, input_type, is_flour, sort_order
		FROM ingredients WHERE recipe_id = ?
		ORDER BY sort_order ASC
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var ing db.Ingredient
		if err := rows.Scan(
			&ing.ID, &ing.RecipeID, &ing.Name, &ing.Value,
			&ing.Unit, &ing.InputType, &ing.IsFlour, &ing.SortOrder,
		); err != nil {
			return nil, err
		}
		r.Ingredients = append(r.Ingredients, ing)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return r, nil
}

// CreateRecipe inserts a new recipe and its ingredients in a single transaction.
func (s *Service) CreateRecipe(req CreateRequest) (*db.RecipeWithIngredients, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck

	res, err := tx.Exec(`
		INSERT INTO recipes (title, description, instructions, doughball_warm_pct, doughball_cold_pct, author, image_data)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, req.Title, req.Description, req.Instructions, req.DoughballWarmPct, req.DoughballColdPct, req.Author, req.ImageData)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()

	if err := insertIngredients(tx, id, req.Ingredients); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetRecipe(id)
}

// UpdateRecipe replaces all recipe fields and re-inserts all ingredients.
func (s *Service) UpdateRecipe(id int64, req UpdateRequest) (*db.RecipeWithIngredients, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck

	_, err = tx.Exec(`
		UPDATE recipes SET
			title = ?, description = ?, instructions = ?,
			doughball_warm_pct = ?, doughball_cold_pct = ?,
			author = ?, image_data = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, req.Title, req.Description, req.Instructions,
		req.DoughballWarmPct, req.DoughballColdPct,
		req.Author, req.ImageData, id)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(`DELETE FROM ingredients WHERE recipe_id = ?`, id); err != nil {
		return nil, err
	}
	if err := insertIngredients(tx, id, req.Ingredients); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetRecipe(id)
}

// ArchiveRecipe soft-deletes a recipe by setting archived_at.
func (s *Service) ArchiveRecipe(id int64) error {
	_, err := s.db.Exec(
		`UPDATE recipes SET archived_at = ? WHERE id = ?`,
		time.Now().UTC(), id,
	)
	return err
}

// RestoreRecipe clears archived_at, moving a recipe back to active.
func (s *Service) RestoreRecipe(id int64) error {
	_, err := s.db.Exec(
		`UPDATE recipes SET archived_at = NULL, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		id,
	)
	return err
}

// PermanentlyDeleteRecipe hard-deletes a recipe and cascades to ingredients.
func (s *Service) PermanentlyDeleteRecipe(id int64) error {
	_, err := s.db.Exec(`DELETE FROM recipes WHERE id = ?`, id)
	return err
}

// insertIngredients inserts a slice of IngredientInput rows inside an active tx.
func insertIngredients(tx *sql.Tx, recipeID int64, ingredients []IngredientInput) error {
	for _, ing := range ingredients {
		if _, err := tx.Exec(`
			INSERT INTO ingredients (recipe_id, name, value, unit, input_type, is_flour, sort_order)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, recipeID, ing.Name, ing.Value, ing.Unit, ing.InputType,
			boolToInt(ing.IsFlour), ing.SortOrder); err != nil {
			return err
		}
	}
	return nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"blorboBaker/internal/db"
	"blorboBaker/internal/parser"
	"blorboBaker/internal/recipe"
)

// App is the main application struct. All exported methods on App are
// automatically bound to the Wails JavaScript runtime.
type App struct {
	ctx context.Context
	db  *db.DB
	svc *recipe.Service
}

// NewApp creates a new App instance.
func NewApp() *App { return &App{} }

// startup is called by Wails when the application starts.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	database, err := db.Open()
	if err != nil {
		runtime.LogFatal(ctx, fmt.Sprintf("Failed to open database: %v", err))
		return
	}
	a.db = database
	a.svc = recipe.NewService(database)
}

// ── Recipe CRUD ───────────────────────────────────────────────────────────────

// ListRecipes returns all active (non-archived) recipes for the sidebar.
func (a *App) ListRecipes() ([]db.RecipeSummary, error) {
	return a.svc.ListRecipes()
}

// ListArchivedRecipes returns all archived recipes for the sidebar archive section.
func (a *App) ListArchivedRecipes() ([]db.RecipeSummary, error) {
	return a.svc.ListArchivedRecipes()
}

// GetRecipe returns a full recipe with its ingredients by ID.
func (a *App) GetRecipe(id int64) (*db.RecipeWithIngredients, error) {
	return a.svc.GetRecipe(id)
}

// CreateRecipe saves a new recipe and returns the persisted record.
func (a *App) CreateRecipe(req recipe.CreateRequest) (*db.RecipeWithIngredients, error) {
	return a.svc.CreateRecipe(req)
}

// UpdateRecipe replaces all fields on an existing recipe.
func (a *App) UpdateRecipe(id int64, req recipe.UpdateRequest) (*db.RecipeWithIngredients, error) {
	return a.svc.UpdateRecipe(id, req)
}

// ArchiveRecipe soft-deletes a recipe by setting its archived_at timestamp.
func (a *App) ArchiveRecipe(id int64) error {
	return a.svc.ArchiveRecipe(id)
}

// RestoreRecipe moves an archived recipe back to the active list.
func (a *App) RestoreRecipe(id int64) error {
	return a.svc.RestoreRecipe(id)
}

// PermanentlyDeleteRecipe hard-deletes a recipe and all its ingredients.
func (a *App) PermanentlyDeleteRecipe(id int64) error {
	return a.svc.PermanentlyDeleteRecipe(id)
}

// ── Parsing ───────────────────────────────────────────────────────────────────

// ParseIngredientInput auto-detects the type of a raw ingredient value string.
func (a *App) ParseIngredientInput(raw string) (db.Ingredient, error) {
	return parser.ParseIngredientInput(raw)
}

// ── Export ────────────────────────────────────────────────────────────────────

// ExportRecipe scales a recipe to the given vessel size and temperature and
// returns the generated markdown string without writing to disk.
func (a *App) ExportRecipe(id int64, req recipe.ExportRequest) (string, error) {
	r, err := a.svc.GetRecipe(id)
	if err != nil {
		return "", err
	}
	scaled, err := recipe.ScaleRecipe(r, req)
	if err != nil {
		return "", err
	}
	return recipe.GenerateMarkdown(r, scaled, req)
}

// SaveExportFile opens a native OS save dialog and writes the given content to
// the chosen path. Returns the path the file was saved to.
func (a *App) SaveExportFile(content string) (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Save Recipe Export",
		DefaultFilename: "recipe.md",
		Filters: []runtime.FileFilter{
			{DisplayName: "Markdown (*.md)", Pattern: "*.md"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil // user cancelled
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("save file: %w", err)
	}
	return path, nil
}

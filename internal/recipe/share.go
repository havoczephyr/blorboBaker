package recipe

import (
	"encoding/json"
	"fmt"

	"blorboBaker/internal/db"
)

const ShareVersion = 1

// SharePacket is the portable .bbaker file format. It contains no internal
// DB IDs so it can be safely shared between installs.
type SharePacket struct {
	Version          int              `json:"version"`
	Title            string           `json:"title"`
	Description      string           `json:"description"`
	Instructions     string           `json:"instructions"`
	Author           string           `json:"author"`
	DoughballWarmPct float64          `json:"doughballWarmPct"`
	DoughballColdPct float64          `json:"doughballColdPct"`
	ImageData        string           `json:"imageData"`
	Ingredients      []ShareIngredient `json:"ingredients"`
}

// ShareIngredient is the portable ingredient representation.
type ShareIngredient struct {
	Name      string  `json:"name"`
	Value     float64 `json:"value"`
	Unit      string  `json:"unit"`
	InputType string  `json:"inputType"`
	IsFlour   bool    `json:"isFlour"`
	SortOrder int     `json:"sortOrder"`
}

// MarshalRecipe serialises a recipe to indented .bbaker JSON bytes.
func MarshalRecipe(r *db.RecipeWithIngredients) ([]byte, error) {
	p := SharePacket{
		Version:          ShareVersion,
		Title:            r.Title,
		Description:      r.Description,
		Instructions:     r.Instructions,
		Author:           r.Author,
		DoughballWarmPct: r.DoughballWarmPct,
		DoughballColdPct: r.DoughballColdPct,
		ImageData:        r.ImageData,
	}
	for _, ing := range r.Ingredients {
		p.Ingredients = append(p.Ingredients, ShareIngredient{
			Name:      ing.Name,
			Value:     ing.Value,
			Unit:      ing.Unit,
			InputType: ing.InputType,
			IsFlour:   ing.IsFlour,
			SortOrder: ing.SortOrder,
		})
	}
	return json.MarshalIndent(p, "", "  ")
}

// UnmarshalRecipe parses .bbaker JSON bytes into a CreateRequest ready for
// insertion into the local database.
func UnmarshalRecipe(data []byte) (CreateRequest, error) {
	var p SharePacket
	if err := json.Unmarshal(data, &p); err != nil {
		return CreateRequest{}, fmt.Errorf("invalid .bbaker file: %w", err)
	}
	if p.Version != ShareVersion {
		return CreateRequest{}, fmt.Errorf("unsupported .bbaker version %d", p.Version)
	}
	req := CreateRequest{
		Title:            p.Title,
		Description:      p.Description,
		Instructions:     p.Instructions,
		Author:           p.Author,
		DoughballWarmPct: p.DoughballWarmPct,
		DoughballColdPct: p.DoughballColdPct,
		ImageData:        p.ImageData,
	}
	for _, si := range p.Ingredients {
		req.Ingredients = append(req.Ingredients, IngredientInput{
			Name:      si.Name,
			Value:     si.Value,
			Unit:      si.Unit,
			InputType: si.InputType,
			IsFlour:   si.IsFlour,
			SortOrder: si.SortOrder,
		})
	}
	return req, nil
}

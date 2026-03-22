package recipe

import (
	"fmt"
	"math"

	"blorboBaker/internal/db"
)

// ExportRequest carries the parameters for a scaled export.
type ExportRequest struct {
	TargetWeightGrams float64 `json:"targetWeightGrams"`
	Temperature       string  `json:"temperature"`       // "warm" | "cold"
	VesselDescription string  `json:"vesselDescription"` // human-readable vessel label for the export doc
}

// ScaledIngredient pairs the original Ingredient with its computed scaled value
// and a human-readable display string.
type ScaledIngredient struct {
	db.Ingredient
	ScaledValue float64 `json:"scaledValue"`
	DisplayStr  string  `json:"displayStr"`
}

// ScaleRecipe computes scaled ingredient amounts for the given target weight and
// temperature, applying the doughball adjustment first.
func ScaleRecipe(r *db.RecipeWithIngredients, req ExportRequest) ([]ScaledIngredient, error) {
	if len(r.Ingredients) == 0 {
		return nil, nil
	}

	// Apply doughball adjustment to the target weight.
	adjustedTarget := applyDoughballAdjustment(req.TargetWeightGrams, &r.Recipe, req.Temperature)

	// Identify the flour ingredient and total percentage sum.
	flour := flourBase(r.Ingredients)
	if flour == nil {
		return nil, fmt.Errorf("no flour ingredient found — mark one ingredient as flour")
	}

	pctSum := sumPercentages(r.Ingredients)
	if pctSum <= 0 {
		// No percentage ingredients — scale proportionally by total batch weight.
		return scaleByWeight(r.Ingredients, adjustedTarget)
	}

	// Flour weight is derived from the target adjusted weight over the total
	// baker's percentage sum (expressed as a decimal, flour = 100%).
	flourWeight := adjustedTarget / (pctSum / 100.0)

	// Reference flour weight for scaling flat-weight and per-part ingredients.
	// We use the stored flour value as the reference batch flour weight.
	refFlourWeight := flour.Value
	if refFlourWeight <= 0 {
		// Fallback: use flourWeight itself (ratio becomes 1).
		refFlourWeight = flourWeight
	}

	ratio := flourWeight / refFlourWeight

	var result []ScaledIngredient
	for _, ing := range r.Ingredients {
		si := ScaledIngredient{Ingredient: ing}
		switch ing.InputType {
		case "percentage":
			si.ScaledValue = flourWeight * (ing.Value / 100.0)
		case "weight":
			si.ScaledValue = ing.Value * ratio
		case "perpart":
			si.ScaledValue = roundPerPart(ing.Value * ratio)
		default:
			si.ScaledValue = ing.Value
		}
		si.DisplayStr = formatScaled(si.ScaledValue, ing.Unit, ing.InputType)
		result = append(result, si)
	}
	return result, nil
}

// applyDoughballAdjustment scales the target weight by the hot or cold
// doughball percentage to account for rise/loss during proofing.
func applyDoughballAdjustment(target float64, r *db.Recipe, temp string) float64 {
	switch temp {
	case "warm":
		if r.DoughballWarmPct > 0 {
			return target * (r.DoughballWarmPct / 100.0)
		}
	case "cold":
		if r.DoughballColdPct > 0 {
			return target * (r.DoughballColdPct / 100.0)
		}
	}
	return target
}

// flourBase returns the first ingredient marked as is_flour, or nil.
func flourBase(ingredients []db.Ingredient) *db.Ingredient {
	for i := range ingredients {
		if ingredients[i].IsFlour {
			return &ingredients[i]
		}
	}
	return nil
}

// scaleByWeight proportionally scales all ingredients when no baker's
// percentages are present. ratio = target / reference total weight.
func scaleByWeight(ingredients []db.Ingredient, target float64) ([]ScaledIngredient, error) {
	total := sumWeights(ingredients)
	if total <= 0 {
		return nil, fmt.Errorf("recipe has no scalable weight ingredients")
	}
	ratio := target / total
	var result []ScaledIngredient
	for _, ing := range ingredients {
		si := ScaledIngredient{Ingredient: ing}
		switch ing.InputType {
		case "weight":
			si.ScaledValue = ing.Value * ratio
		case "perpart":
			si.ScaledValue = roundPerPart(ing.Value * ratio)
		default:
			si.ScaledValue = ing.Value
		}
		si.DisplayStr = formatScaled(si.ScaledValue, ing.Unit, ing.InputType)
		result = append(result, si)
	}
	return result, nil
}

// sumWeights sums the Value fields of all weight-type ingredients.
func sumWeights(ingredients []db.Ingredient) float64 {
	var sum float64
	for _, ing := range ingredients {
		if ing.InputType == "weight" {
			sum += ing.Value
		}
	}
	return sum
}

// sumPercentages sums the Value fields of all percentage-type ingredients.
func sumPercentages(ingredients []db.Ingredient) float64 {
	var sum float64
	for _, ing := range ingredients {
		if ing.InputType == "percentage" {
			sum += ing.Value
		}
	}
	return sum
}

// roundPerPart rounds to the nearest whole number, enforcing a minimum of 1.
func roundPerPart(v float64) float64 {
	rounded := math.Round(v)
	if rounded < 1 {
		return 1
	}
	return rounded
}

// formatScaled returns a human-readable amount string.
func formatScaled(v float64, unit string, inputType string) string {
	switch inputType {
	case "percentage":
		// Scaled value is always in grams; ignore the stored "%" unit.
		if v >= 1000 {
			return fmt.Sprintf("%.2f kg", v/1000)
		}
		return fmt.Sprintf("%.0fg", v)
	case "perpart":
		n := int(v)
		if unit == "" || unit == "whole" {
			return fmt.Sprintf("%d whole", n)
		}
		return fmt.Sprintf("%d %s", n, unit)
	default:
		if v >= 1000 && (unit == "g" || unit == "") {
			return fmt.Sprintf("%.2f kg", v/1000)
		}
		if v < 1 {
			return fmt.Sprintf("%.1f %s", v, unit)
		}
		return fmt.Sprintf("%.1f%s", v, unit)
	}
}

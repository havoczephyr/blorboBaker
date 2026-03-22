package parser

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"blorboBaker/internal/db"
)

var (
	// percentageRe matches "65%", "65.5 %", "100%"
	percentageRe = regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*%$`)

	// perPartUnitRe matches "2 eggs", "1 whole", "3 cloves", etc.
	perPartUnitRe = regexp.MustCompile(
		`(?i)^(\d+)\s*(whole|egg|eggs?|piece|pieces?|clove|cloves?|pinch|pinches|bunch|bunches|tbsp|tsp|cup|cups?)$`,
	)

	// bareIntRe matches a bare integer with no unit — treated as per-part
	bareIntRe = regexp.MustCompile(`^\d+$`)

	// weightRe matches "500g", "1.5 kg", "250ml", "8oz"
	weightRe = regexp.MustCompile(`(?i)^(\d+(?:\.\d+)?)\s*(g|kg|mg|oz|lb|ml|l)$`)
)

// ParseIngredientInput auto-detects the type of a raw ingredient value string
// typed by the user and returns a partially-filled Ingredient with Value, Unit,
// and InputType populated.
//
// Priority: percentage → per-part (with unit) → weight → bare integer (per-part)
func ParseIngredientInput(raw string) (db.Ingredient, error) {
	s := strings.TrimSpace(raw)

	if m := percentageRe.FindStringSubmatch(s); m != nil {
		v, _ := strconv.ParseFloat(m[1], 64)
		return db.Ingredient{Value: v, Unit: "%", InputType: "percentage"}, nil
	}

	if m := perPartUnitRe.FindStringSubmatch(s); m != nil {
		v, _ := strconv.ParseFloat(m[1], 64)
		return db.Ingredient{Value: v, Unit: strings.ToLower(m[2]), InputType: "perpart"}, nil
	}

	if m := weightRe.FindStringSubmatch(s); m != nil {
		v, _ := strconv.ParseFloat(m[1], 64)
		return db.Ingredient{Value: v, Unit: strings.ToLower(m[2]), InputType: "weight"}, nil
	}

	if bareIntRe.MatchString(s) {
		v, _ := strconv.ParseFloat(s, 64)
		return db.Ingredient{Value: v, Unit: "whole", InputType: "perpart"}, nil
	}

	return db.Ingredient{}, fmt.Errorf("cannot parse ingredient value: %q", raw)
}

package recipe

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"text/template"
	"time"

	"blorboBaker/internal/db"
)

var tempRe = regexp.MustCompile(`\{(\d+(?:\.\d+)?)(C|F)\}`)

func expandTemps(s string) string {
	return tempRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := tempRe.FindStringSubmatch(m)
		n, _ := strconv.ParseFloat(sub[1], 64)
		if sub[2] == "C" {
			f := math.Round(n*9/5 + 32)
			return fmt.Sprintf("%g°C (%.0f°F)", n, f)
		}
		c := math.Round((n - 32) * 5 / 9)
		return fmt.Sprintf("%g°F (%.0f°C)", n, c)
	})
}

// \b word boundaries prevent matching digits like 21/2 or 1/200
var fracRe = regexp.MustCompile(`\b(1/2|2/3|1/3|3/4|1/4|1/8|3/8|5/8|7/8)\b`)

var fracMap = map[string]string{
	"1/2": "½", "1/3": "⅓", "2/3": "⅔",
	"1/4": "¼", "3/4": "¾",
	"1/8": "⅛", "3/8": "⅜", "5/8": "⅝", "7/8": "⅞",
}

func expandFractions(s string) string {
	return fracRe.ReplaceAllStringFunc(s, func(m string) string {
		if r, ok := fracMap[m]; ok {
			return r
		}
		return m
	})
}

const exportTemplate = `# {{.Title}}

> {{.Description}}
{{- if .ImageData}}

![Recipe Photo]({{.ImageData}})
{{- end}}

**Exported:** {{.ExportDate}}
**Vessel:** {{.VesselDescription}} — {{printf "%.0f" .TargetWeight}}g target ({{.TempLabel}} proof)
{{- if .AdjustedWeight}}
**Doughball ({{.TempLabel}} proof):** {{printf "%.0f" .AdjPct}}% fill → cut at {{printf "%.0f" .AdjustedWeight}}g per ball
{{- end}}

---

## Ingredients

| Ingredient | Amount |
|---|---|
{{- range .Ingredients}}
| {{.Name}} | {{.DisplayStr}} |
{{- end}}

{{- if .HasPercentages}}
**Total percentage base:** ~{{printf "%.1f" .TotalPct}}%
{{- end}}

---

## Method

{{.Instructions}}

---

*Created by {{.AuthorLine}} using BlorboBaker · {{.ExportDate}}*
`

type exportData struct {
	Title             string
	Description       string
	ExportDate        string
	VesselDescription string
	TargetWeight      float64
	TempLabel         string
	AdjPct            float64
	AdjustedWeight    float64
	Ingredients       []exportIngredient
	TotalPct          float64
	HasPercentages    bool
	Instructions      string
	ImageData         string
	AuthorLine        string
}

type exportIngredient struct {
	Name       string
	DisplayStr string
}

// GenerateMarkdown produces a printable markdown string from a scaled recipe.
func GenerateMarkdown(r *db.RecipeWithIngredients, scaled []ScaledIngredient, req ExportRequest) (string, error) {
	tmpl, err := template.New("export").Parse(exportTemplate)
	if err != nil {
		return "", fmt.Errorf("export: parse template: %w", err)
	}

	var tempLabel string
	var adjPct, adjWeight float64
	switch req.Temperature {
	case "warm":
		tempLabel = "warm"
		adjPct = r.DoughballWarmPct
	case "cold":
		tempLabel = "cold"
		adjPct = r.DoughballColdPct
	default:
		tempLabel = "ambient"
	}
	if adjPct > 0 {
		adjWeight = req.TargetWeightGrams * (adjPct / 100.0)
	}

	var ingredients []exportIngredient
	var totalPct float64
	var hasPercentages bool
	for _, si := range scaled {
		ingredients = append(ingredients, exportIngredient{
			Name:       si.Name,
			DisplayStr: si.DisplayStr,
		})
		if si.InputType == "percentage" {
			totalPct += si.Value
			hasPercentages = true
		}
	}

	vesselDesc := req.VesselDescription
	if vesselDesc == "" {
		vesselDesc = fmt.Sprintf("%.0fg", req.TargetWeightGrams)
	}

	authorLine := r.Author
	if authorLine == "" {
		authorLine = "a baker"
	}

	data := exportData{
		Title:             r.Title,
		Description:       r.Description,
		ExportDate:        time.Now().Format("2 January 2006"),
		VesselDescription: vesselDesc,
		TargetWeight:      req.TargetWeightGrams,
		TempLabel:         tempLabel,
		AdjPct:            adjPct,
		AdjustedWeight:    adjWeight,
		Ingredients:       ingredients,
		TotalPct:          totalPct,
		HasPercentages:    hasPercentages,
		Instructions:      expandFractions(expandTemps(strings.TrimSpace(r.Instructions))),
		ImageData:         r.ImageData,
		AuthorLine:        authorLine,
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("export: execute template: %w", err)
	}
	return buf.String(), nil
}


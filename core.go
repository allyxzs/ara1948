package main

// ara1948 core: corn and maize traditions notebook (pure, testable, stdlib only).

import (
	"fmt"
	"math"
	"sort"
)

type BundleInput struct {
	Dish       string `json:"dish"`
	Servings   int    `json:"servings"`
	SugarLevel int    `json:"sugar_level"`
}

type dish struct {
	Origin       string
	TimeMin      int
	CornPerServ  float64 // grams of corn (fresh kernels or meal) per serving
	HusksPerServ float64
	Fresh        bool
	PerServingG  map[string]float64
}

var dishes = map[string]dish{
	"pamonha": {"Goiás / festa junina", 90, 180, 2, true, map[string]float64{
		"milk": 40, "sugar": 25, "butter": 8, "queijo_coalho": 20, "salt": 1}},
	"curau": {"Festa junina", 40, 160, 0, true, map[string]float64{
		"milk": 120, "sugar": 30, "cinnamon": 1}},
	"polenta": {"Italian-Brazilian", 45, 70, 0, false, map[string]float64{
		"water": 350, "butter": 10, "parmesan": 15, "salt": 2}},
	"angu": {"Minas Gerais", 35, 60, 0, false, map[string]float64{
		"water": 300, "butter": 8, "salt": 2}},
	"cuscuz_milho": {"Nordeste", 20, 80, 0, false, map[string]float64{
		"coconut_milk": 40, "butter": 8, "sugar": 10}},
	"bolo_milho": {"Festa junina", 55, 120, 1, true, map[string]float64{
		"sugar": 45, "egg": 30, "milk": 50, "butter": 15, "baking_powder": 3}},
	"milho_cozido": {"Festa junina / street", 30, 200, 1, true, map[string]float64{
		"butter": 10, "salt": 2}},
	"pipoca": {"Cinema / festa junina", 10, 45, 0, false, map[string]float64{
		"oil": 12, "salt": 2, "sugar": 15}},
}

type BundleResult struct {
	Dish         string             `json:"dish"`
	Origin       string             `json:"origin"`
	Servings     int                `json:"servings"`
	CornKg       float64            `json:"corn_kg"`
	Ears         int                `json:"ears"`
	Husks        int                `json:"husks"`
	IngredientsG map[string]float64 `json:"ingredients_g"`
	TimeMin      int                `json:"time_min"`
	Warnings     []string           `json:"warnings"`
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func bundle(in BundleInput) (BundleResult, error) {
	d, ok := dishes[in.Dish]
	if !ok {
		names := make([]string, 0, len(dishes))
		for name := range dishes {
			names = append(names, name)
		}
		sort.Strings(names)
		return BundleResult{}, fmt.Errorf("unknown dish: %s (try %v)", in.Dish, names)
	}
	if in.Servings < 1 || in.Servings > 100 {
		return BundleResult{}, fmt.Errorf("servings must be between 1 and 100")
	}
	if in.SugarLevel < 0 || in.SugarLevel > 3 {
		return BundleResult{}, fmt.Errorf("sugar_level must be between 0 and 3")
	}
	ingredients := map[string]float64{}
	for name, per := range d.PerServingG {
		grams := per * float64(in.Servings)
		if name == "sugar" {
			grams = per * float64(in.Servings) * float64(in.SugarLevel) / 2
		}
		ingredients[name] = math.Round(grams)
	}
	cornKg := round2(d.CornPerServ * float64(in.Servings) / 1000)
	ears := 0
	if d.Fresh {
		ears = int(math.Ceil(d.CornPerServ * float64(in.Servings) / 140))
	}
	warnings := []string{}
	if d.Fresh {
		warnings = append(warnings, "fresh_season")
	}
	if d.HusksPerServ > 0 {
		warnings = append(warnings, "wash_husks")
	}
	if in.Dish == "polenta" || in.Dish == "angu" {
		warnings = append(warnings, "stir_polenta")
	}
	if in.SugarLevel == 0 {
		if _, hasSugar := d.PerServingG["sugar"]; hasSugar {
			warnings = append(warnings, "no_sugar")
		}
	}
	return BundleResult{
		Dish: in.Dish, Origin: d.Origin, Servings: in.Servings,
		CornKg: cornKg, Ears: ears,
		Husks:        int(math.Ceil(d.HusksPerServ * float64(in.Servings))),
		IngredientsG: ingredients, TimeMin: d.TimeMin, Warnings: warnings,
	}, nil
}

func demoInput() BundleInput {
	return BundleInput{Dish: "pamonha", Servings: 12, SugarLevel: 2}
}

type chartRow struct {
	Label string
	Value float64
}

func chartData() []chartRow {
	rows := []chartRow{}
	for name, d := range dishes {
		label := name
		rows = append(rows, chartRow{Label: label, Value: d.CornPerServ})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Value == rows[j].Value {
			return rows[i].Label < rows[j].Label
		}
		return rows[i].Value > rows[j].Value
	})
	for i := range rows {
		rows[i].Label = replaceUnderscores(rows[i].Label)
	}
	return rows
}

func replaceUnderscores(s string) string {
	out := []byte(s)
	for i, c := range out {
		if c == '_' {
			out[i] = ' '
		}
	}
	return string(out)
}

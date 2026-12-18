package main

import (
	"strings"
	"testing"
)

func TestDemoPamonha(t *testing.T) {
	r, err := bundle(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.CornKg != 2.16 || r.Ears != 16 || r.Husks != 24 {
		t.Fatalf("corn/ears/husks = %v/%d/%d", r.CornKg, r.Ears, r.Husks)
	}
	if r.IngredientsG["sugar"] != 300 {
		t.Fatalf("sugar = %v", r.IngredientsG["sugar"])
	}
	joined := strings.Join(r.Warnings, ",")
	if !strings.Contains(joined, "fresh_season") || !strings.Contains(joined, "wash_husks") {
		t.Fatalf("warnings = %v", r.Warnings)
	}
}

func TestSugarLevelAndPolenta(t *testing.T) {
	zero, _ := bundle(BundleInput{Dish: "curau", Servings: 4, SugarLevel: 0})
	if zero.IngredientsG["sugar"] != 0 {
		t.Fatalf("sugar 0 = %v", zero.IngredientsG["sugar"])
	}
	if !strings.Contains(strings.Join(zero.Warnings, ","), "no_sugar") {
		t.Fatalf("warnings = %v", zero.Warnings)
	}
	polenta, _ := bundle(BundleInput{Dish: "polenta", Servings: 6, SugarLevel: 2})
	if polenta.Ears != 0 || polenta.Husks != 0 {
		t.Fatalf("polenta ears/husks = %d/%d", polenta.Ears, polenta.Husks)
	}
	if !strings.Contains(strings.Join(polenta.Warnings, ","), "stir_polenta") {
		t.Fatalf("warnings = %v", polenta.Warnings)
	}
}

func TestAllDishesAndValidation(t *testing.T) {
	for name := range dishes {
		r, err := bundle(BundleInput{Dish: name, Servings: 3, SugarLevel: 1})
		if err != nil || r.CornKg <= 0 {
			t.Fatalf("%s: %v %+v", name, err, r)
		}
	}
	for _, bad := range []BundleInput{
		{Dish: "pizza", Servings: 3, SugarLevel: 1},
		{Dish: "angu", Servings: 0, SugarLevel: 1},
		{Dish: "angu", Servings: 3, SugarLevel: 9},
	} {
		if _, err := bundle(bad); err == nil {
			t.Fatalf("expected error for %+v", bad)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("chart not deterministic")
	}
	if !strings.Contains(graficoSVG(), "milho cozido") {
		t.Fatal("chart missing label")
	}
	if len(chartData()) != 8 {
		t.Fatalf("rows = %d", len(chartData()))
	}
}

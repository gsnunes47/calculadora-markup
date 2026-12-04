package main

import (
	"encoding/json"
	"testing"
)

func TestAppCalculate(t *testing.T) {
	tests := []struct {
		name, cost, quantity string
		want                 CalculationResult
	}{
		{"cálculo normal", "1000", "300", CalculationResult{"1900", "570000", "90"}},
		{"sem acréscimo", "500", "49", CalculationResult{"500", "24500", "0"}},
		{"arredondamento delegado ao domínio", "501", "50", CalculationResult{"1253", "62650", "150"}},
		{"inteiro acima do limite seguro do JS", "9007199254740993", "1",
			CalculationResult{"9007199254740993", "9007199254740993", "0"}},
		{"máximo int64", "9223372036854775807", "1",
			CalculationResult{"9223372036854775807", "9223372036854775807", "0"}},
	}
	app := &App{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := app.Calculate(tt.cost, tt.quantity)
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if got != tt.want {
				t.Errorf("resultado = %+v; esperado %+v", got, tt.want)
			}
		})
	}
}

func TestAppCalculateErros(t *testing.T) {
	tests := []struct {
		name, cost, quantity string
	}{
		{"custo vazio", "", "1"},
		{"custo fracionário", "10.50", "1"},
		{"custo em reais", "10,50", "1"},
		{"custo fora de int64", "9223372036854775808", "1"},
		{"quantidade vazia", "1000", ""},
		{"quantidade fracionária", "1000", "1.5"},
		{"quantidade fora de int64", "1000", "9223372036854775808"},
		{"custo zero", "0", "1"},
		{"custo negativo", "-1", "1"},
		{"quantidade zero", "1000", "0"},
		{"quantidade negativa", "1000", "-1"},
		{"overflow do cálculo", "9223372036854775807", "50"},
	}
	app := &App{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := app.Calculate(tt.cost, tt.quantity)
			if err == nil {
				t.Fatal("esperado erro")
			}
			if got != (CalculationResult{}) {
				t.Errorf("resultado em caso de erro = %+v; esperado vazio", got)
			}
		})
	}
}

func TestCalculationResultJSON(t *testing.T) {
	result, err := (&App{}).Calculate("9007199254740993", "1")
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"unitPrice":"9007199254740993","totalPrice":"9007199254740993","markup":"0"}`
	if string(data) != want {
		t.Errorf("JSON = %s; esperado %s", data, want)
	}
}

func TestAppCalculateWithMarkup(t *testing.T) {
	app := &App{}
	got, err := app.CalculateWithMarkup("1000", "300", "25")
	if err != nil {
		t.Fatal(err)
	}
	if want := (CalculationResult{"1250", "375000", "25"}); got != want {
		t.Errorf("resultado = %+v; esperado %+v", got, want)
	}
	for _, percent := range []string{"", "1.5", "-1", "9223372036854775808"} {
		t.Run(percent, func(t *testing.T) {
			if _, err := app.CalculateWithMarkup("1000", "300", percent); err == nil {
				t.Fatal("esperado erro para markup inválido")
			}
		})
	}
	large, err := app.CalculateWithMarkup("1", "1", "9223372036854775807")
	if err != nil || large.Markup != "9223372036854775807" {
		t.Fatalf("percentual grande perdeu precisão: %+v, %v", large, err)
	}
	// Uma edição manual não modifica a próxima seleção automática.
	auto, err := app.Calculate("1000", "300")
	if err != nil || auto.Markup != "90" {
		t.Fatalf("regra automática alterada: %+v, %v", auto, err)
	}
}

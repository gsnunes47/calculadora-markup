package pricing

import (
	"math"
	"testing"
)

func TestCalculateWithMarkup(t *testing.T) {
	tests := []struct {
		name                   string
		cost, quantity, markup int64
		want                   Result
	}{
		{"substitui tabela", 1000, 300, 25, Result{1250, 375000, 25}},
		{"zero manual", 1000, 300, 0, Result{1000, 300000, 0}},
		{"arredonda antes do total", 501, 50, 150, Result{1253, 62650, 150}},
		{"arredonda para baixo", 501, 1, 90, Result{952, 952, 90}},
		{"arredonda para cima", 502, 1, 90, Result{954, 954, 90}},
		{"percentual grande válido", 1, 1, math.MaxInt64, Result{92233720368547759, 92233720368547759, math.MaxInt64}},
		{"limite unitário válido", 4854406335186724109, 1, 90, Result{math.MaxInt64, math.MaxInt64, 90}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateWithMarkup(tt.cost, tt.quantity, tt.markup)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("resultado = %+v; esperado %+v", got, tt.want)
			}
		})
	}
}

func TestCalculateWithMarkupErros(t *testing.T) {
	tests := []struct {
		name                   string
		cost, quantity, markup int64
	}{
		{"custo zero", 0, 1, 10},
		{"quantidade zero", 1000, 0, 10},
		{"markup negativo", 1000, 1, -1},
		{"overflow unitário", math.MaxInt64, 1, 100},
		{"overflow da parcela restante", 199, 1, 5000000000000000000},
		{"overflow por arredondamento", 4854406335186724110, 1, 90},
		{"overflow total", math.MaxInt64, 2, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateWithMarkup(tt.cost, tt.quantity, tt.markup)
			if err == nil || got != (Result{}) {
				t.Errorf("esperado erro e resultado vazio; recebido %+v, %v", got, err)
			}
		})
	}
}

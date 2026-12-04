package pricing

import "testing"

func Test299(t *testing.T) {
	// R$ 10,00 e 299 unidades: usa a coluna de 100, com acréscimo de 100%.
	got, err := Markup(1000, 299)

    // t.Logf("Markup: %v", got)
    // t.Logf("Erro: %v", err)
	
	if err != nil {
		t.Fatalf("Markup retornou um erro inesperado: %v", err)
	}

	const want int64 = 100
	if got != want {
		t.Errorf("Markup(1000, 299) = %d; esperado %d", got, want)
	}
}

func Test300(t *testing.T) {
	// R$ 10,00 e 300 unidades: usa a coluna de 300, com acréscimo de 90%.
	got, err := Markup(1000, 300)

    // t.Logf("Markup: %v", got)
    // t.Logf("Erro: %v", err)
	
	if err != nil {
		t.Fatalf("Markup retornou um erro inesperado: %v", err)
	}

	const want int64 = 90
	if got != want {
		t.Errorf("Markup(1000, 300) = %d; esperado %d", got, want)
	}
}

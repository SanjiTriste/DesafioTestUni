package calculadora

import "testing"

func TestSoma(t *testing.T) {
	resultado := Soma(10, 5)
	esperado := 15.0

	if resultado != esperado {
		t.Errorf("Esperado %.2f, mas recebeu %.2f", esperado, resultado)
	}
}

func TestSubtracao(t *testing.T) {
	resultado := Subtracao(10, 5)
	esperado := 5.0

	if resultado != esperado {
		t.Errorf("Esperado %.2f, mas recebeu %.2f", esperado, resultado)
	}
}

func TestMultiplicacao(t *testing.T) {
	resultado := Multiplicacao(10, 5)
	esperado := 50.0

	if resultado != esperado {
		t.Errorf("Esperado %.2f, mas recebeu %.2f", esperado, resultado)
	}
}

func TestDivisao(t *testing.T) {
	resultado := Divisao(10, 5)
	esperado := 2.0

	if resultado != esperado {
		t.Errorf("Esperado %.2f, mas recebeu %.2f", esperado, resultado)
	}
}
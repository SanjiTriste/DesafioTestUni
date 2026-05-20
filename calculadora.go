package calculadora

func Soma(a, b float64) float64 {
	return a + b
}

func Subtracao(a, b float64) float64 {
	return a - b
}

func Multiplicacao(a, b float64) float64 {
	return a * b
}

func Divisao(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}
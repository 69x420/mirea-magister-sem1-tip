package work

// Fib — неоптимальный рекурсивный расчёт чисел Фибоначчи (CPU-нагрузка).
func Fib(n int) int {
	if n < 2 {
		return n
	}
	return Fib(n-1) + Fib(n-2)
}

// FibFast — оптимизированный итеративный расчёт чисел Фибоначчи.
func FibFast(n int) int {
	if n < 2 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

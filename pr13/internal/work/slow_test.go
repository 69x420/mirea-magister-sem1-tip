package work

import "testing"

func TestFibMatchesFast(t *testing.T) {
	for n := 0; n <= 20; n++ {
		if got, want := FibFast(n), Fib(n); got != want {
			t.Fatalf("n=%d: FibFast=%d, Fib=%d", n, got, want)
		}
	}
}

func BenchmarkFib(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Fib(30)
	}
}

func BenchmarkFibFast(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = FibFast(30)
	}
}

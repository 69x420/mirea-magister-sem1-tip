package mathx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSum_Table(t *testing.T) {
	cases := []struct {
		name string
		a    int
		b    int
		want int
	}{
		{name: "положительные", a: 2, b: 3, want: 5},
		{name: "с отрицательным", a: 10, b: -5, want: 5},
		{name: "нули", a: 0, b: 0, want: 0},
		{name: "два отрицательных", a: -7, b: -3, want: -10},
		{name: "большие числа", a: 1_000_000, b: 2_000_000, want: 3_000_000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Sum(tc.a, tc.b)
			if got != tc.want {
				t.Fatalf("Sum(%d,%d)=%d; want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestDivide_OkAndError(t *testing.T) {
	t.Run("обычное деление", func(t *testing.T) {
		got, err := Divide(10, 2)
		require.NoError(t, err)
		assert.Equal(t, 5, got)
	})

	t.Run("отрицательный делитель", func(t *testing.T) {
		got, err := Divide(9, -3)
		require.NoError(t, err)
		assert.Equal(t, -3, got)
	})

	t.Run("деление на ноль", func(t *testing.T) {
		got, err := Divide(10, 0)
		assert.Error(t, err)
		assert.Equal(t, 0, got)
		assert.EqualError(t, err, "divide by zero")
	})

	t.Run("ноль делится на число", func(t *testing.T) {
		got, err := Divide(0, 5)
		require.NoError(t, err)
		assert.Equal(t, 0, got)
	})
}

func TestMustDivide_Panic(t *testing.T) {
	t.Run("успешное деление", func(t *testing.T) {
		require.NotPanics(t, func() {
			res := MustDivide(8, 2)
			assert.Equal(t, 4, res)
		})
	})

	t.Run("паника при делении на ноль", func(t *testing.T) {
		require.Panics(t, func() {
			_ = MustDivide(8, 0)
		})
	})
}

func BenchmarkSum(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Sum(123, 456)
	}
}

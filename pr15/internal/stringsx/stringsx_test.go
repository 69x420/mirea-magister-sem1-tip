package stringsx

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClip(t *testing.T) {
	tests := []struct {
		name string
		s    string
		max  int
		want string
	}{
		{name: "пустая строка", s: "", max: 5, want: ""},
		{name: "max=0", s: "hello", max: 0, want: ""},
		{name: "max<0", s: "hello", max: -3, want: ""},
		{name: "max == len(s)", s: "hello", max: 5, want: "hello"},
		{name: "max > len(s)", s: "hello", max: 10, want: "hello"},
		{name: "обычная обрезка", s: "hello world", max: 5, want: "hello"},
		{name: "один символ", s: "g", max: 1, want: "g"},
		{name: "обрезка до одного", s: "go", max: 1, want: "g"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Clip(tt.s, tt.max)
			assert.Equal(t, tt.want, got)
		})
	}
}

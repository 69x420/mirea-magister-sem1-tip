package stringsx

// Clip возвращает s, обрезанную до max.
// Для упрощения в рамках ПЗ обрезка выполняется по байтам.
func Clip(s string, max int) string {
	if max < 0 {
		max = 0
	}
	if len(s) <= max {
		return s
	}
	return s[:max]
}

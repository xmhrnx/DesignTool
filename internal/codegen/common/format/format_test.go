package format

import "testing"

func TestNum(t *testing.T) {
	tests := []struct {
		in   float64
		num  string
		px   string
		ival int
	}{
		{12, "12", "12px", 12},
		{1.5, "1.5", "1.5px", 2},
		{0.33333, "0.333", "0.333px", 0},
		{-0.0001, "0", "0", 0},
		{-2.5, "-2.5", "-2.5px", -3},
		{100.10, "100.1", "100.1px", 100},
	}
	for _, tt := range tests {
		if got := Num(tt.in); got != tt.num {
			t.Errorf("Num(%v) = %q, want %q", tt.in, got, tt.num)
		}
		if got := Px(tt.in); got != tt.px {
			t.Errorf("Px(%v) = %q, want %q", tt.in, got, tt.px)
		}
		if got := Int(tt.in); got != tt.ival {
			t.Errorf("Int(%v) = %d, want %d", tt.in, got, tt.ival)
		}
	}
}

package units

import "testing"

func TestNumbersAndLengths(t *testing.T) {
	if got := Numbers("10-5 .5.5,1e2"); len(got) != 5 || got[1] != -5 || got[3] != 0.5 || got[4] != 100 {
		t.Fatalf("numbers = %v", got)
	}
	if v, ok := Length("1in", 0); !ok || v != 96 {
		t.Fatalf("1in = %v", v)
	}
	if v, ok := Length("50%", 200); !ok || v != 100 {
		t.Fatalf("50%% = %v", v)
	}
	if _, ok := Length("12furlongs", 0); ok {
		t.Fatal("unknown unit accepted")
	}
}

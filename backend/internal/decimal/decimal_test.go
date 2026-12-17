package decimal

import "testing"

func TestParseAndFormat(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"50", "50.0000"},
		{"125.5", "125.5000"},
		{"250.1234", "250.1234"},
		{"250.12345", "250.1235"},
		{"-10.25", "-10.2500"},
		{"1000000000.00", "1000000000.0000"},
	}

	for _, tc := range cases {
		got, err := Parse(tc.in)
		if err != nil {
			t.Fatalf("Parse(%q) failed: %v", tc.in, err)
		}
		if got.String() != tc.want {
			t.Fatalf("Parse(%q) = %s, want %s", tc.in, got.String(), tc.want)
		}
	}
}

func TestArithmetic(t *testing.T) {
	price, _ := Parse("124")
	factor, _ := Parse("1.10")
	tp1 := price.Mul(factor)
	if tp1.String() != "136.4000" {
		t.Fatalf("124 * 1.10 = %s, want 136.4000", tp1.String())
	}

	slFactor, _ := Parse("0.95")
	sl := price.Mul(slFactor)
	if sl.String() != "117.8000" {
		t.Fatalf("124 * 0.95 = %s, want 117.8000", sl.String())
	}

	q, err := FromInt(10).Div(FromInt(3))
	if err != nil {
		t.Fatal(err)
	}
	if q.String() != "3.3333" {
		t.Fatalf("10 / 3 = %s, want 3.3333", q.String())
	}
}

func TestIDXTickSize(t *testing.T) {
	cases := []struct {
		price    int64
		wantTick int64
		valid    bool
	}{
		{50, 1, true},
		{199, 1, true},
		{200, 2, true},
		{201, 2, false},
		{250, 2, true},
		{500, 5, true},
		{503, 5, false},
		{2000, 10, true},
		{5000, 25, true},
	}

	for _, tc := range cases {
		p := FromInt(tc.price)
		if got := IDXTickSize(p); got != FromInt(tc.wantTick) {
			t.Fatalf("IDXTickSize(%d) = %s, want %d", tc.price, got.String(), tc.wantTick)
		}
		if got := IsValidIDXTick(p); got != tc.valid {
			t.Fatalf("IsValidIDXTick(%d) = %v, want %v", tc.price, got, tc.valid)
		}
	}
}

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

func TestRoundToIDXTick(t *testing.T) {
	slRaw, _ := Parse("139.6500")
	if got := RoundDownToIDXTick(slRaw); got != FromInt(139) {
		t.Fatalf("RoundDownToIDXTick(139.65) = %s, want 139", got.String())
	}
	tp1Raw, _ := Parse("161.7000")
	if got := RoundUpToIDXTick(tp1Raw); got != FromInt(162) {
		t.Fatalf("RoundUpToIDXTick(161.70) = %s, want 162", got.String())
	}
	tp2Raw, _ := Parse("169.0500")
	if got := RoundUpToIDXTick(tp2Raw); got != FromInt(170) {
		t.Fatalf("RoundUpToIDXTick(169.05) = %s, want 170", got.String())
	}
	// Bracket Rp200-Rp500 uses tick Rp2
	midDown, _ := Parse("203.9000")
	if got := RoundDownToIDXTick(midDown); got != FromInt(202) {
		t.Fatalf("RoundDownToIDXTick(203.90) = %s, want 202", got.String())
	}
	midUp, _ := Parse("202.1000")
	if got := RoundUpToIDXTick(midUp); got != FromInt(204) {
		t.Fatalf("RoundUpToIDXTick(202.10) = %s, want 204", got.String())
	}
}

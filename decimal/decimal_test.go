package decimal

import (
	"encoding/json"
	"errors"
	"math/big"
	"testing"
)

func TestParseStringRoundTrip(t *testing.T) {
	tests := map[string]string{
		"0":        "0",
		"123":      "123",
		"-123":     "-123",
		"123.45":   "123.45",
		".25":      "0.25",
		"001.2300": "1.23",
		"-0.00":    "0",
	}

	for input, want := range tests {
		got, err := Parse(input)
		if err != nil {
			t.Fatalf("Parse(%q): %v", input, err)
		}
		if got.String() != want {
			t.Fatalf("Parse(%q).String() = %q, want %q", input, got.String(), want)
		}
	}
}

func TestParseInvalid(t *testing.T) {
	for _, input := range []string{"", ".", "+", "1.2.3", "abc", "1e9"} {
		_, err := Parse(input)
		if err == nil {
			t.Fatalf("Parse(%q) succeeded unexpectedly", input)
		}
		if !errors.Is(err, ErrInvalid) {
			t.Fatalf("Parse(%q) error = %v, want ErrInvalid", input, err)
		}
	}
}

func TestCoeffScaleRoundTrip(t *testing.T) {
	d, err := NewFromCoeffScale(big.NewInt(12345), 2)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := d.String(), "123.45"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if got, want := d.Coeff().String(), "12345"; got != want {
		t.Fatalf("Coeff() = %q, want %q", got, want)
	}
	if got, want := d.Scale(), int32(2); got != want {
		t.Fatalf("Scale() = %d, want %d", got, want)
	}
}

func TestCompareIgnoresScale(t *testing.T) {
	a := MustParse("1.20")
	b := MustParse("1.2")
	if !a.Equal(b) {
		t.Fatalf("%s should equal %s", a, b)
	}
	if got := a.Cmp(b); got != 0 {
		t.Fatalf("Cmp = %d, want 0", got)
	}
}

func TestAddDifferentScales(t *testing.T) {
	a := MustParse("1.23")
	b := MustParse("4.5")
	got, err := a.Add(b)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "5.73" {
		t.Fatalf("Add = %s, want 5.73", got)
	}
}

func TestSubDifferentScales(t *testing.T) {
	a := MustParse("10")
	b := MustParse("0.25")
	got, err := a.Sub(b)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "9.75" {
		t.Fatalf("Sub = %s, want 9.75", got)
	}
}

func TestMulAdjustsScale(t *testing.T) {
	a := MustParse("1.20")
	b := MustParse("3")
	got, err := a.Mul(b)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "3.6" {
		t.Fatalf("Mul = %s, want 3.6", got)
	}
}

func TestQuoRequiresContext(t *testing.T) {
	_, err := MustParse("1").Quo(MustParse("3"), Context{})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("Quo without precision error = %v, want ErrInvalid", err)
	}
}

func TestQuo(t *testing.T) {
	got, err := MustParse("1").Quo(MustParse("3"), Context{
		Precision: 4,
		Rounding:  ToNearestEven,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "0.3333" {
		t.Fatalf("Quo = %s, want 0.3333", got)
	}
}

func TestDivisionByZero(t *testing.T) {
	_, err := MustParse("1").Quo(MustParse("0"), Context{Precision: 2})
	if !errors.Is(err, ErrDivisionByZero) {
		t.Fatalf("Quo division by zero error = %v, want ErrDivisionByZero", err)
	}
}

func TestRoundHalfEven(t *testing.T) {
	tests := map[string]string{
		"1.225": "1.22",
		"1.235": "1.24",
		"1.245": "1.24",
		"1.255": "1.26",
	}

	for input, want := range tests {
		got, err := MustParse(input).Round(2, ToNearestEven)
		if err != nil {
			t.Fatalf("Round(%q): %v", input, err)
		}
		if got.String() != want {
			t.Fatalf("Round(%q) = %s, want %s", input, got, want)
		}
	}
}

func TestRoundDirections(t *testing.T) {
	tests := []struct {
		name string
		in   string
		mode RoundingMode
		want string
	}{
		{"to zero positive", "1.29", ToZero, "1.2"},
		{"to zero negative", "-1.29", ToZero, "-1.2"},
		{"away positive", "1.21", AwayFromZero, "1.3"},
		{"away negative", "-1.21", AwayFromZero, "-1.3"},
		{"positive inf positive", "1.21", ToPositiveInf, "1.3"},
		{"positive inf negative", "-1.21", ToPositiveInf, "-1.2"},
		{"negative inf positive", "1.21", ToNegativeInf, "1.2"},
		{"negative inf negative", "-1.21", ToNegativeInf, "-1.3"},
	}

	for _, tt := range tests {
		got, err := MustParse(tt.in).Round(1, tt.mode)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if got.String() != tt.want {
			t.Fatalf("%s: got %s, want %s", tt.name, got, tt.want)
		}
	}
}

func TestMarshalText(t *testing.T) {
	got, err := MustParse("12.30").MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "12.3" {
		t.Fatalf("MarshalText = %q, want 12.3", got)
	}
}

func TestUnmarshalText(t *testing.T) {
	var d Decimal
	if err := d.UnmarshalText([]byte("45.67")); err != nil {
		t.Fatal(err)
	}
	if d.String() != "45.67" {
		t.Fatalf("UnmarshalText = %s, want 45.67", d)
	}
}

func TestJSONTextEncoding(t *testing.T) {
	type payload struct {
		Amount Decimal `json:"amount"`
	}

	b, err := json.Marshal(payload{Amount: MustParse("12.34")})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"amount":"12.34"}` {
		t.Fatalf("Marshal = %s, want JSON string decimal", b)
	}

	var p payload
	if err := json.Unmarshal([]byte(`{"amount":"56.78"}`), &p); err != nil {
		t.Fatal(err)
	}
	if p.Amount.String() != "56.78" {
		t.Fatalf("Unmarshal amount = %s, want 56.78", p.Amount)
	}
}

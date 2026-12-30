// Parsing, formatting and arithmetic of amounts.

package monetary

import (
	"math"
	"math/big"
	"math/rand/v2"
	"strings"
	"testing"
)

const maxGLB = "3402823669209384634633746074317.68211455"

func TestParseGLB(t *testing.T) {
	for _, tc := range []struct{ input, want, units string }{
		{"0", "0.00000000", "0"},
		{"0001.20", "1.20000000", "120000000"},
		{"0.12345678", "0.12345678", "12345678"},
		{"0.0000000100", "0.00000001", "1"},
		{"0.00010000", "0.00010000", "10000"},
		{"1", "1.00000000", "100000000"},
		{maxGLB, maxGLB, "340282366920938463463374607431768211455"},
		{strings.Repeat("0", 40) + "1", "1.00000000", "100000000"},
	} {
		a, err := ParseGLB(tc.input)
		if err != nil || a.String() != tc.want || a.Units().String() != tc.units {
			t.Fatalf("%q: got %v, %v", tc.input, a, err)
		}
	}
	for _, s := range []string{"", "-1", "+1", ".5", "1.", "1.2.3", "1,5", " 1", "1e1", "1_000", "0.000000015", "0.000000001"} {
		if _, err := ParseGLB(s); err != ErrInvalidAmount {
			t.Errorf("%q: %v", s, err)
		}
	}
	for _, s := range []string{"3402823669209384634633746074317.68211456", strings.Repeat("9", 1000)} {
		if _, err := ParseGLB(s); err != ErrOverflow {
			t.Errorf("overflow: %v", err)
		}
	}
}

func TestAmountArithmetic(t *testing.T) {
	max, err := ParseGLB(maxGLB)
	if err != nil {
		t.Fatal(err)
	}
	one := Amount{15: 1}
	two := Amount{15: 2}
	if one.Cmp(two) >= 0 || two.Cmp(one) <= 0 || one.Cmp(one) != 0 {
		t.Fatal("comparison")
	}
	if got, err := one.Add(one); err != nil || got != two {
		t.Fatal(got, err)
	}
	if got, err := two.Sub(one); err != nil || got != one {
		t.Fatal(got, err)
	}
	if got, err := two.Sub(two); err != nil || got != (Amount{}) {
		t.Fatal(got, err)
	}
	if _, err := max.Add(one); err != ErrOverflow {
		t.Fatal(err)
	}
	if _, err := one.Sub(two); err != ErrUnderflow {
		t.Fatal(err)
	}
	if got, err := max.MulDivFloor(math.MaxUint64, math.MaxUint64); err != nil || got != max {
		t.Fatal(got, err)
	}
	if got, err := two.MulDivFloor(2, 3); err != nil || got != one {
		t.Fatal(got, err)
	}
	if _, err := max.MulDivFloor(2, 1); err != ErrOverflow {
		t.Fatal(err)
	}
	if _, err := one.MulDivFloor(1, 0); err != ErrZeroDenominator {
		t.Fatal(err)
	}
	total := Sum(max, one)
	if total.Cmp(new(big.Int).Lsh(big.NewInt(1), 128)) != 0 {
		t.Fatal(total)
	}
	if _, err := FromUnits(total); err != ErrOverflow {
		t.Fatal(err)
	}
	if _, err := FromUnits(nil); err != ErrInvalidAmount {
		t.Fatal(err)
	}
	if _, err := FromUnits(big.NewInt(-1)); err != ErrUnderflow {
		t.Fatal(err)
	}
	if got, err := FromUnits(big.NewInt(256)); err != nil || got != (Amount{14: 1}) {
		t.Fatal(got, err)
	}
}

func FuzzGLBRoundTrip(f *testing.F) {
	f.Add(uint64(0), uint64(0))
	f.Add(uint64(math.MaxUint64), uint64(math.MaxUint64))
	f.Fuzz(func(t *testing.T, hi, lo uint64) {
		n := new(big.Int).SetUint64(hi)
		n.Lsh(n, 64).Add(n, new(big.Int).SetUint64(lo))
		a, err := FromUnits(n)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ParseGLB(a.String())
		if err != nil || got != a {
			t.Fatal(got, err)
		}
	})
}

func TestUnitsIndependence(t *testing.T) {
	n := new(big.Int).Lsh(big.NewInt(1), 120)
	a, err := FromUnits(n)
	if err != nil {
		t.Fatal(err)
	}
	n.SetInt64(0)
	want := Amount{0: 1}
	if a != want {
		t.Fatal("FromUnits retained input storage")
	}
	x, y := a.Units(), a.Units()
	x.SetInt64(0)
	if a != want || y.Cmp(new(big.Int).Lsh(big.NewInt(1), 120)) != 0 || a.Units().Cmp(y) != 0 {
		t.Fatal("Units returned shared storage")
	}
}

func TestAmountProperties(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	check := func(i int, op string, want *big.Int, got Amount, err error) {
		t.Helper()
		var wantErr error
		if want.Sign() < 0 {
			wantErr = ErrUnderflow
		} else if want.BitLen() > 128 {
			wantErr = ErrOverflow
		}
		if err != wantErr || (err == nil && new(big.Int).SetBytes(got[:]).Cmp(want) != 0) {
			t.Fatalf("case %d %s: got %x, %v, want %s units, %v", i, op, got[:], err, want, wantErr)
		}
	}
	for i := 0; i < 256; i++ {
		var a, b Amount
		for j := range a {
			a[j], b[j] = byte(rng.Uint64()), byte(rng.Uint64())
		}
		x, y := new(big.Int).SetBytes(a[:]), new(big.Int).SetBytes(b[:])
		if a.Cmp(b) != x.Cmp(y) || a.Units().Cmp(x) != 0 {
			t.Fatal("comparison or conversion", i)
		}
		parsed, err := ParseGLB(a.String())
		check(i, "ParseGLB", x, parsed, err)
		sum := new(big.Int).Add(x, y)
		if Sum(a, b).Cmp(sum) != 0 {
			t.Fatal("sum", i)
		}
		got, err := a.Add(b)
		check(i, "Add", sum, got, err)
		got, err = a.Sub(b)
		check(i, "Sub", new(big.Int).Sub(x, y), got, err)
		n, d := rng.Uint64(), rng.Uint64()|1
		product := new(big.Int).Mul(x, new(big.Int).SetUint64(n))
		want := new(big.Int).Div(product, new(big.Int).SetUint64(d))
		got, err = a.MulDivFloor(n, d)
		check(i, "MulDivFloor", want, got, err)
	}
}

// Subsidy schedule, fee window and fee adjustment.

package monetary

import (
	"math"
	"math/big"
	"slices"
	"testing"
)

func TestSubsidy(t *testing.T) {
	for h, want := range map[uint64]string{0: "0.00000000", 1: "10.00000000", 105119: "10.00000000", 105120: "9.00000000", 12 * 105120: "2.82429536", 21 * 105120: "1.09418989", 22 * 105120: "1.00000000", math.MaxUint64: "1.00000000"} {
		got, err := BaseSubsidy(h)
		if err != nil || got.String() != want {
			t.Fatal(h, got, err)
		}
	}
	if got, err := BlockSubsidy(2016, nil); err != nil || got.String() != "10.00000000" {
		t.Fatal(got, err)
	}
	if _, err := BlockSubsidy(2017, nil); err == nil {
		t.Fatal("missing history")
	}
	fees := make([]Amount, 2016)
	for i := range fees {
		fees[i] = Amount{15: 3}
		if i < 1008 {
			fees[i][15] = 6
		}
	}
	if got, err := BlockSubsidy(2017, fees); err != nil || got.String() != "9.99999998" || fees[0][15] != 6 {
		t.Fatal(got, err)
	}
	for i := range fees {
		fees[i], _ = ParseGLB("0.04")
	}
	if got, err := BlockSubsidy(2017, fees); err != nil || got.String() != "9.98000000" {
		t.Fatal(got, err)
	}
	for i := range fees {
		fees[i], _ = ParseGLB(maxGLB)
	}
	if got, err := BlockSubsidy(2017, fees); err != nil || got.String() != "5.00000000" {
		t.Fatal(got, err)
	}
	if got, err := BlockSubsidy(2312640, fees); err != nil || got.String() != "1.00000000" {
		t.Fatal(got, err)
	}
}

func TestRewardMaturity(t *testing.T) {
	if RewardMaturityBlocks != 1 {
		t.Fatalf("reward maturity: got %d blocks, want 1", RewardMaturityBlocks)
	}
}

func TestSubsidyReductions(t *testing.T) {
	// Keep the reference ratio and interval independent of production constants.
	for i := uint64(1); i <= 23; i++ {
		for _, h := range []uint64{i*105120 - 1, i * 105120, i*105120 + 1} {
			ratio := big.NewRat(1_000_000_000, 1)
			for j := uint64(0); j < h/105120; j++ {
				ratio.Mul(ratio, big.NewRat(9, 10))
			}
			want := max(int64(100_000_000), new(big.Int).Quo(ratio.Num(), ratio.Denom()).Int64())
			if got, err := BaseSubsidy(h); err != nil || got.Units().Cmp(big.NewInt(want)) != 0 {
				t.Fatalf("height %d: got %v, %v, want %d units", h, got, err, want)
			}
		}
	}
}

func TestFeeWindow(t *testing.T) {
	for _, h := range []uint64{0, 1, 2016} {
		history := []Amount{{15: 9}}
		if got, err := MedianFees(h, history); err != nil || got != (Amount{}) {
			t.Fatal(h, got, err)
		}
		want := "10.00000000"
		if h == 0 {
			want = "0.00000000"
		}
		if got, err := BlockSubsidy(h, history); err != nil || got.String() != want {
			t.Fatal(h, got, err)
		}
	}
	for _, n := range []int{0, 2015, 2017} {
		history := make([]Amount, n)
		if _, err := MedianFees(2017, history); err == nil {
			t.Fatal("median accepted window size", n)
		}
		if _, err := BlockSubsidy(2017, history); err == nil {
			t.Fatal("subsidy accepted window size", n)
		}
	}
}

func TestMedianFees(t *testing.T) {
	// Rotate the values so the central pair differs before and after sorting.
	for _, tc := range []struct{ step, want int }{{1, 1007}, {2, 2015}} {
		fees := make([]Amount, 2016)
		for i := range fees {
			n := tc.step * ((i + 500) % len(fees))
			fees[i] = Amount{14: byte(n >> 8), 15: byte(n)}
		}
		before := slices.Clone(fees)
		want := Amount{14: byte(tc.want >> 8), 15: byte(tc.want)}
		if got, err := MedianFees(2017, fees); err != nil || got != want {
			t.Fatal(tc.step, got, err)
		}
		if !slices.Equal(fees, before) {
			t.Fatal("median modified fee history")
		}
	}
	fees := make([]Amount, 2016)
	for i := range fees {
		for j := range fees[i] {
			fees[i][j] = 0xff
		}
	}
	if got, err := MedianFees(2017, fees); err != nil || got.String() != maxGLB {
		t.Fatal(got, err)
	}
}

func TestSubsidyAdjustment(t *testing.T) {
	for _, tc := range []struct {
		height    uint64
		fee, want string
	}{
		// The initial discount is capped at 5 GLB.
		{2017, "9.99999999", "5.00000001"},
		{2017, "10", "5.00000000"},
		{2017, "10.00000002", "5.00000000"},
		// At reduction 21 the base is 1.09418989 GLB.
		{21 * 105120, "0.18837977", "1.00000001"},
		{21 * 105120, "0.18837978", "1.00000000"},
		{21 * 105120, "0.18837980", "1.00000000"},
	} {
		fee, err := ParseGLB(tc.fee)
		if err != nil {
			t.Fatal(err)
		}
		fees := make([]Amount, 2016)
		for i := range fees {
			fees[i] = fee
		}
		if got, err := BlockSubsidy(tc.height, fees); err != nil || got.String() != tc.want {
			t.Fatal(tc, got, err)
		}
	}
}

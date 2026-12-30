//go:build testnet

// Genesis issuance of the test profile.

package monetary

import "testing"

func TestGenesisIssuance(t *testing.T) {
	if GenesisTransactionCount != 1_000 || GenesisInitialAmount != 100_000_000 || GenesisTotalAmount != 100_000_000_000 {
		t.Fatalf("testnet genesis: %d x %d units, total %d", GenesisTransactionCount, uint64(GenesisInitialAmount), uint64(GenesisTotalAmount))
	}
	if GenesisInitialAmount*GenesisTransactionCount != GenesisTotalAmount {
		t.Fatal("genesis total mismatch")
	}
}

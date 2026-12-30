//go:build !testnet

// Genesis issuance of the production profile.

package monetary

import "testing"

func TestGenesisIssuance(t *testing.T) {
	if GenesisTransactionCount != 10 || GenesisInitialAmount != 10_000_000_000 || GenesisTotalAmount != 100_000_000_000 {
		t.Fatalf("mainnet genesis: %d x %d units, total %d", GenesisTransactionCount, uint64(GenesisInitialAmount), uint64(GenesisTotalAmount))
	}
	if GenesisInitialAmount*GenesisTransactionCount != GenesisTotalAmount {
		t.Fatal("genesis total mismatch")
	}
}

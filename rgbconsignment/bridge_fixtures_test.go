package rgbconsignment

import (
	"encoding/binary"
	"encoding/hex"
	"testing"
)

// Consignments the bridge made on the dev signet with rgb-lib: what the mint wallet sent to a
// recipient (consignment_out of the mint), and what a user wallet exported for a burn.
const bridgeContractID = "rgb:Ridn2CNN-roDb90a-RHSJ_ml-9oisvDH-LYvmiQ9-khBPP7Y"

func TestParseBridgeMints(t *testing.T) {
	for _, tc := range []struct {
		path      string
		witnesses int
		minted    uint64
	}{
		{"../testdata/bfa-mint-signet-16c56afc.rgb", 3, 8787},
		{"../testdata/bfa-mint-signet-f2c944db.rgb", 3, 103825},
	} {
		info := parseFixture(t, tc.path)
		last := requireBridgeTransfer(t, info, tc.witnesses)
		if len(last.Transitions) != 1 || last.Transitions[0].TransitionType != tsMint {
			t.Fatalf("%s: last witness = %+v, want one mint", tc.path, last.Transitions)
		}
		mint := last.Transitions[0]
		if len(mint.FungibleAllocations) != 1 || mint.FungibleAllocations[0].AssignmentType != osAsset ||
			mint.FungibleAllocations[0].Total != tc.minted {
			t.Errorf("%s: mint allocations = %+v, want %d of the asset", tc.path, mint.FungibleAllocations, tc.minted)
		}
		if got := globalUint64(t, mint.Globals, gsIssuedSupply); got != tc.minted {
			t.Errorf("%s: issued supply = %d, want %d", tc.path, got, tc.minted)
		}
	}
}

func TestParseBridgeBurns(t *testing.T) {
	const burnReason = "b33a1664c1cbc87e2ede38e242e3893e09c74c33002eb17a126a3a89ad190770"
	for _, tc := range []struct {
		path      string
		witnesses int
		burned    uint64
		change    uint64
	}{
		{"../testdata/bfa-burn-signet-0c26b38c.rgb", 4, 28645, 33172},
		{"../testdata/bfa-burn-signet-bd07d0f2.rgb", 17, 11255, 18230},
	} {
		info := parseFixture(t, tc.path)
		last := requireBridgeTransfer(t, info, tc.witnesses)
		if len(last.Transitions) != 2 || last.Transitions[0].TransitionType != tsTransfer || last.Transitions[1].TransitionType != tsBurn {
			t.Fatalf("%s: last witness = %+v, want a transfer and a burn", tc.path, last.Transitions)
		}
		if total := last.Transitions[0].FungibleAllocations[0].Total; total != tc.change {
			t.Errorf("%s: transfer total = %d, want %d", tc.path, total, tc.change)
		}
		burn := last.Transitions[1]
		if got := globalUint64(t, burn.Globals, gsBurnedAsset); got != tc.burned {
			t.Errorf("%s: burned = %d, want %d", tc.path, got, tc.burned)
		}
		if got := globalHex(t, burn.Globals, gsBurnReason); got != burnReason {
			t.Errorf("%s: burn reason = %s, want %s", tc.path, got, burnReason)
		}
	}
}

// requireBridgeTransfer checks the transfer is of the bridged asset and returns its last witness.
func requireBridgeTransfer(t *testing.T, info *Info, witnesses int) WitnessInfo {
	t.Helper()
	if info.IsContract() || info.Genesis.ContractID != bridgeContractID || info.Genesis.ChainNet != "sb" {
		t.Fatalf("kind/contract/chain = %q/%s/%s", info.Kind, info.Genesis.ContractID, info.Genesis.ChainNet)
	}
	if len(info.Witnesses) != witnesses {
		t.Fatalf("witnesses = %d, want %d", len(info.Witnesses), witnesses)
	}
	return info.Witnesses[witnesses-1]
}

func globalHex(t *testing.T, globals []GlobalEntry, globalType uint16) string {
	t.Helper()
	for _, g := range globals {
		if g.GlobalType == globalType {
			return g.ValueHex
		}
	}
	t.Fatalf("global %d missing in %+v", globalType, globals)
	return ""
}

func globalUint64(t *testing.T, globals []GlobalEntry, globalType uint16) uint64 {
	t.Helper()
	value, err := hex.DecodeString(globalHex(t, globals, globalType))
	if err != nil || len(value) != 8 {
		t.Fatalf("global %d = %x, want 8 bytes", globalType, value)
	}
	return binary.LittleEndian.Uint64(value)
}

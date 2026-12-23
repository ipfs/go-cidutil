package cidutil

import (
	"testing"

	"github.com/ipfs/go-cid"
)

func TestScanForCidNoMatchClearsCidStr(t *testing.T) {
	i, j, c, cidStr := ScanForCid([]byte("prefix QmNotAValidCid suffix"))
	if c != cid.Undef {
		t.Fatalf("expected cid.Undef, got %v", c)
	}
	if i != len("prefix QmNotAValidCid suffix") || j != i {
		t.Fatalf("expected i=j=%d, got i=%d j=%d", len("prefix QmNotAValidCid suffix"), i, j)
	}
	if cidStr != "" {
		t.Fatalf("expected empty cidStr when no CID found, got %q", cidStr)
	}
}

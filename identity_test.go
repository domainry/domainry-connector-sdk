package connector

import "testing"

func TestCurrentIdentity(t *testing.T) {
	want := Identity{
		SDKVersion:      "v0.1.0-dev.26",
		ContractVersion: "connector-contract-v26",
		ContractSHA256:  "a4194a3a28e581d90bceb94a6bd43cda091132db13d45da4759321a2f772b468",
	}
	if got := CurrentIdentity(); got != want {
		t.Fatalf("CurrentIdentity() = %+v, want %+v", got, want)
	}
}

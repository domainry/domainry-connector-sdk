package connector

import "testing"

func TestCurrentIdentity(t *testing.T) {
	want := Identity{
		SDKVersion:      "v0.1.0-dev.25",
		ContractVersion: "connector-contract-v25",
		ContractSHA256:  "8c07a2970518520004a7dd72eefe107565cbe4ef4f55251018a61f83ccbedc65",
	}
	if got := CurrentIdentity(); got != want {
		t.Fatalf("CurrentIdentity() = %+v, want %+v", got, want)
	}
}

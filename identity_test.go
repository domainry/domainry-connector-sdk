package connector

import "testing"

func TestCurrentIdentity(t *testing.T) {
	want := Identity{
		SDKVersion:      "v0.1.0-dev.27",
		ContractVersion: "connector-contract-v27",
		ContractSHA256:  "88c7c6158e78f9ceb6cb64368ee9f7ecafb87f2d794a61ecc80ca0d294221855",
	}
	if got := CurrentIdentity(); got != want {
		t.Fatalf("CurrentIdentity() = %+v, want %+v", got, want)
	}
}

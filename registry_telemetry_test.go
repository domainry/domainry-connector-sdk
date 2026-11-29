package connector

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/domainry/domainry-foundation/telemetry"
)

type telemetryAdapter struct {
	descriptor ProviderDescriptor
	err        error
}

func (a *telemetryAdapter) Descriptor() ProviderDescriptor { return a.descriptor }

func (a *telemetryAdapter) Call(context.Context, CallRequest) (CallResult, error) {
	return CallResult{}, a.err
}

func TestFrozenAdapterRecordsBoundedConnectorCallMetrics(t *testing.T) {
	descriptor := memberProvider(t).Descriptor()
	tests := []struct {
		name    string
		err     error
		outcome string
	}{
		{name: "success", outcome: telemetry.LibraryOutcomeSuccess},
		{name: "unavailable", err: RetryableError("provider.temporarily_unavailable", errors.New("upstream unavailable")), outcome: telemetry.LibraryOutcomeUnavailable},
		{name: "uncertain", err: UncertainError("provider.write_uncertain", errors.New("response lost")), outcome: telemetry.LibraryOutcomeUncertain},
	}
	for _, test := range tests {
		registry := NewRegistry()
		if err := registry.Register(&telemetryAdapter{descriptor: descriptor, err: test.err}); err != nil {
			t.Fatal(err)
		}
		provider, ok := registry.Provider(descriptor.ConnectorKey, descriptor.ProviderKey)
		if !ok {
			t.Fatal("registered provider did not resolve")
		}
		_, _ = provider.Call(t.Context(), CallRequest{})
		metric := `domainry_library_operation_duration_seconds_count{library="connectors",operation="call",outcome="` + test.outcome + `"}`
		if output := telemetry.LibraryOpenMetrics(t.Context()); !strings.Contains(output, metric) {
			t.Fatalf("connector metric missing %q:\n%s", metric, output)
		}
	}
}

func TestConnectorLibraryOutcomeIsClosed(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "success", want: telemetry.LibraryOutcomeSuccess},
		{name: "timeout", err: context.DeadlineExceeded, want: telemetry.LibraryOutcomeTimeout},
		{name: "cancelled", err: context.Canceled, want: telemetry.LibraryOutcomeTimeout},
		{name: "rate limited", err: RetryableError("provider.rate_limited", nil), want: telemetry.LibraryOutcomeRateLimited},
		{name: "retryable", err: RetryableError("provider.temporarily_unavailable", nil), want: telemetry.LibraryOutcomeUnavailable},
		{name: "uncertain", err: UncertainError("provider.write_uncertain", nil), want: telemetry.LibraryOutcomeUncertain},
		{name: "permanent", err: PermanentError("provider.invalid_request", nil), want: telemetry.LibraryOutcomeError},
		{name: "unknown", err: errors.New("unknown"), want: telemetry.LibraryOutcomeError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := connectorLibraryOutcome(test.err); got != test.want {
				t.Fatalf("outcome=%q want=%q", got, test.want)
			}
		})
	}
}

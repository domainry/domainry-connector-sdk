package connector_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestConnectorCompilesFromOutsideTheRepositoryModule(t *testing.T) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve current file")
	}
	repositoryRoot := filepath.Dir(currentFile)
	externalRoot := t.TempDir()
	goMod := []byte("module example.com/connector-project\n\ngo 1.26.0\n\nrequire github.com/domainry/domainry-connector-sdk v0.0.0\n\nreplace github.com/domainry/domainry-connector-sdk => " + repositoryRoot + "\n")
	if err := os.WriteFile(filepath.Join(externalRoot, "go.mod"), goMod, 0o600); err != nil {
		t.Fatal(err)
	}
	source := []byte(`package connector

import (
	"context"

	"github.com/domainry/domainry-connector-sdk"
	"github.com/domainry/domainry-connector-sdk/calendar"
	"github.com/domainry/domainry-connector-sdk/calendarwrite"
	"github.com/domainry/domainry-connector-sdk/mail"
	"github.com/domainry/domainry-connector-sdk/mailattachment"
	"github.com/domainry/domainry-connector-sdk/mailwrite"
 "github.com/domainry/domainry-connector-sdk/web"
)

var _ = connector.ProviderDescriptor.ValidateOperationInput
var CalendarLookup = connector.CallOperation[calendar.EventsRequest, calendar.EventsPage]{ConnectorKey:"private", ProviderKey:"calendar", Key:calendar.EventsOperationKey, ContractSHA256:calendar.OperationSHA256(calendar.EventsOperationKey)}
var _ = calendar.ResolveAvailability
var CalendarCreate = connector.CallOperation[calendarwrite.CreateRequest, calendarwrite.Result]{ConnectorKey:"private", ProviderKey:"calendar", Key:calendarwrite.CreateOperationKey, ContractSHA256:calendarwrite.OperationSHA256(calendarwrite.CreateOperationKey)}
var CalendarUpdate = connector.CallOperation[calendarwrite.UpdateRequest, calendarwrite.Result]{ConnectorKey:"private", ProviderKey:"calendar", Key:calendarwrite.UpdateOperationKey, ContractSHA256:calendarwrite.OperationSHA256(calendarwrite.UpdateOperationKey)}
var _ = calendarwrite.UpdateRequest.ValidateAgainst
var MailLookup = connector.CallOperation[mail.ReadRequest, mail.Message]{ConnectorKey:"private", ProviderKey:"mail", Key:mail.ReadOperationKey, ContractSHA256:mail.OperationSHA256(mail.ReadOperationKey)}
var _ = mail.MessagesPage.Validate
var MailAttachmentDownload = connector.CallOperation[mailattachment.DownloadRequest, mailattachment.DownloadResult]{ConnectorKey:"private", ProviderKey:"mail", Key:mailattachment.DownloadOperationKey, ContractSHA256:mailattachment.OperationSHA256(mailattachment.DownloadOperationKey)}
var _ = mailattachment.DownloadResult.Decode
var MailSend = connector.CallOperation[mailwrite.SendRequest, mailwrite.Result]{ConnectorKey:"private", ProviderKey:"mail", Key:mailwrite.SendOperationKey, ContractSHA256:mailwrite.OperationSHA256(mailwrite.SendOperationKey)}
var MailReply = connector.CallOperation[mailwrite.ReplyRequest, mailwrite.Result]{ConnectorKey:"private", ProviderKey:"mail", Key:mailwrite.ReplyOperationKey, ContractSHA256:mailwrite.OperationSHA256(mailwrite.ReplyOperationKey)}
var _ = mailwrite.ReplyRequest.ValidateAgainst
var WebLookup = connector.CallOperation[web.FetchRequest, web.Page]{ConnectorKey:"private", ProviderKey:"web", Key:web.FetchOperationKey, ContractSHA256:web.OperationSHA256(web.FetchOperationKey)}
var _ = web.NormalizeURL
var _ = web.SearchResult.Validate

type Request struct { MemberID string ` + "`json:\"member_id\"`" + ` }
type Response struct { Name string ` + "`json:\"name\"`" + ` }

type ProjectProvider struct { connector.Adapter }

type StreamSink struct{}
func (StreamSink) Commit(context.Context, connector.StreamCheckpoint) error { return nil }

func (ProjectProvider) ValidateConfig(connector.Connection) error { return nil }

func (ProjectProvider) TestConnection(context.Context, connector.TestConnectionRequest) (connector.TestConnectionResult, error) {
	return connector.TestConnectionResult{Connected: true}, nil
}

func (ProjectProvider) VerifyWebhook(context.Context, connector.VerifyWebhookRequest) (connector.VerifiedWebhook, error) {
	return connector.VerifiedWebhook{EventType: "member.updated", ExternalID: "event-1", Payload: []byte(` + "`{\"member_id\":\"member-1\"}`" + `)}, nil
}

func (ProjectProvider) Reconcile(context.Context, connector.ReconcileRequest) (connector.ReconcileResult, error) {
	return connector.ReconcileResult{Outcome: connector.ReconciliationSucceeded}, nil
}

func (ProjectProvider) Streams(connector.Connection) []connector.StreamDescriptor {
	return []connector.StreamDescriptor{{Key:"messages", StateVersion:1}}
}
func (ProjectProvider) RunStream(ctx context.Context, request connector.StreamRequest, sink connector.StreamSink) error {
	return sink.Commit(ctx, connector.StreamCheckpoint{State: []byte(` + "`{}`" + `)})
}

func (ProjectProvider) AuthorizationURL(connector.OAuthAuthorizationRequest) (string, error) { return "https://example.test/authorize", nil }
func (ProjectProvider) ExchangeAuthorizationCode(context.Context, connector.OAuthCodeExchangeRequest) (connector.OAuthTokens, error) { return connector.OAuthTokens{AccessToken:"private-token", TokenType:"Bearer"}, nil }
func (ProjectProvider) OAuthConnectionTestScopes() ([][]string, bool) { return [][]string{{"profile"}}, true }
var _ connector.OAuthConnectionTestScopeProvider = ProjectProvider{}
func (ProjectProvider) OAuthOperationScopes(key string) ([][]string, bool) { return [][]string{{"records.read"}}, key == "get_member" }
var _ connector.OAuthOperationScopeProvider = ProjectProvider{}
var _ = connector.ResolveOAuthOperationScopes
var _ connector.OAuthAuthorizer = ProjectProvider{}

var _ connector.ConfigValidator = ProjectProvider{}
var _ connector.ConnectionTester = ProjectProvider{}
var _ connector.WebhookVerifier = ProjectProvider{}
var _ connector.Reconciler = ProjectProvider{}
var _ connector.StreamProcessor = ProjectProvider{}
var _ connector.StreamSink = StreamSink{}

func classifiedFailures(cause error) []error {
	return []error{
		connector.RetryableError("acme.rate_limited", cause),
		connector.PermanentError("acme.request_rejected", cause),
		connector.UncertainError("acme.delivery_unknown", cause),
	}
}

var GetMember = connector.CallOperation[Request, Response]{
	ConnectorKey: "member_center", ProviderKey: "acme",
	Key: "get_member", ContractSHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	Reliability: connector.ReliabilityContract{Effect: connector.EffectRead, Idempotency: connector.IdempotencyContract{Strategy: connector.IdempotencyNatural}, Reconciliation: connector.ReconciliationNone, Compensation: connector.CompensationContract{Mode: connector.CompensationNone}},
}
var SendNotice = connector.EnqueueOperation[Request]{
	ConnectorKey: "member_center", ProviderKey: "acme",
	Key: "send_notice", ContractSHA256: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	Reliability: connector.ReliabilityContract{Effect: connector.EffectWrite, Idempotency: connector.IdempotencyContract{Strategy: connector.IdempotencyProviderKey, KeyRetentionSeconds: 86400}, Reconciliation: connector.ReconciliationProviderLookup, Compensation: connector.CompensationContract{Mode: connector.CompensationNone}},
}
var SyncMember = connector.StartOperation[Request]{
	ConnectorKey: "member_center", ProviderKey: "acme",
	Key: "sync_member", ContractSHA256: "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
	Reliability: connector.ReliabilityContract{Effect: connector.EffectWrite, Idempotency: connector.IdempotencyContract{Strategy: connector.IdempotencyProviderKey, KeyRetentionSeconds: 86400}, Reconciliation: connector.ReconciliationProviderLookup, Compensation: connector.CompensationContract{Mode: connector.CompensationNone}},
}

func Providers() (connector.ProviderSet, error) {
	call, err := connector.BindCall(GetMember, func(context.Context, connector.TypedRequest[Request]) (connector.TypedResult[Response], error) {
		return connector.TypedResult[Response]{Output: Response{Name: "Ada"}}, nil
	})
	if err != nil { return connector.ProviderSet{}, err }
	enqueue, err := connector.BindEnqueueDelivery(SendNotice, func(context.Context, connector.TypedRequest[Request]) (connector.DeliveryResult, error) {
		return connector.DeliveryResult{ResponseRef: "delivery-1"}, nil
	})
	if err != nil { return connector.ProviderSet{}, err }
	start, err := connector.BindStartOperationDelivery(SyncMember, func(context.Context, connector.TypedRequest[Request]) (connector.DeliveryResult, error) {
		return connector.DeliveryResult{ResponseRef: "remote-operation-1"}, nil
	})
	if err != nil { return connector.ProviderSet{}, err }
	provider, err := connector.NewProvider(connector.ProviderSchema{
		ConnectorKey: "member_center", ProviderKey: "acme", ProviderRevision: "provider-v1",
		ConfigFields: []connector.ConfigField{{Key: "region", Name: "Region", Type: connector.ConfigFieldSelect, Default: []byte(` + "`\"us\"`" + `), Validation: connector.ConfigValidation{Options: []string{"us", "eu"}}}},
		SecretFields: []connector.SecretField{{Key: "api_key", Name: "API key", Required: true, CredentialKind: connector.SecretCredentialAPIKey, MaterialFormat: connector.SecretMaterialOpaque, RotationPolicy: connector.SecretRotationManual, ExpiryPolicy: connector.SecretExpiryOptional, TestRequirement: connector.SecretTestWhenBound}},
	}, call, enqueue, start)
	if err != nil { return connector.ProviderSet{}, err }
	return connector.ProviderSet{Providers: []connector.Adapter{ProjectProvider{Adapter: provider}}}, nil
}
`)
	if err := os.WriteFile(filepath.Join(externalRoot, "connector.go"), source, 0o600); err != nil {
		t.Fatal(err)
	}
	command := exec.Command("go", "mod", "tidy")
	command.Dir = externalRoot
	command.Env = append(os.Environ(), "GOWORK=off")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("external project cannot resolve connector dependencies: %v\n%s", err, output)
	}
	command = exec.Command("go", "test", "./...")
	command.Dir = externalRoot
	command.Env = append(os.Environ(), "GOWORK=off")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("external project cannot compile connector: %v\n%s", err, output)
	}

	invalid := []byte(`package connector

import (
	"context"

	"github.com/domainry/domainry-connector-sdk"
)

func invalid(ctx context.Context, gateway connector.Gateway) {
	_, _ = connector.Call(ctx, gateway, SendNotice, Request{MemberID: "member-1"})
}
`)
	if err := os.WriteFile(filepath.Join(externalRoot, "invalid.go"), invalid, 0o600); err != nil {
		t.Fatal(err)
	}
	command = exec.Command("go", "test", "./...")
	command.Dir = externalRoot
	command.Env = append(os.Environ(), "GOWORK=off")
	output, err := command.CombinedOutput()
	if err == nil {
		t.Fatal("enqueue operation compiled through the synchronous Call API")
	}
	if !strings.Contains(string(output), "EnqueueOperation") || !strings.Contains(string(output), "CallOperation") {
		t.Fatalf("external compile failure did not prove operation kind separation: %v\n%s", err, output)
	}

	noInvoker := []byte(`package connector

import "github.com/domainry/domainry-connector-sdk"

var _ connector.Invoker
`)
	if err := os.WriteFile(filepath.Join(externalRoot, "invalid.go"), noInvoker, 0o600); err != nil {
		t.Fatal(err)
	}
	command = exec.Command("go", "test", "./...")
	command.Dir = externalRoot
	command.Env = append(os.Environ(), "GOWORK=off")
	output, err = command.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "undefined: connector.Invoker") {
		t.Fatalf("public optional Invoker unexpectedly compiled: %v\n%s", err, output)
	}
}

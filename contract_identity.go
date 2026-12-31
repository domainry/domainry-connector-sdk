package connector

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"strings"
)

const ContractSHA256 = "88c7c6158e78f9ceb6cb64368ee9f7ecafb87f2d794a61ecc80ca0d294221855"

const contractMaterial = `connector-contract-v27
PackagePath=github.com/domainry/domainry-connector-sdk
ProviderDescriptor.ValidateOperationInput=BoundStrictDecoderWithoutTransport
OperationInput=RequireNonNullValueBeforeDispatch
CallOperation[Input,Output]{ConnectorKey,ProviderKey,Key,ContractSHA256,Reliability}
EnqueueOperation[Input]{ConnectorKey,ProviderKey,Key,ContractSHA256,Reliability}
StartOperation[Input]{ConnectorKey,ProviderKey,Key,ContractSHA256,Reliability}
TypedRequest[Input]{Input,Connection,RequestRef,Headers,Secrets,Delivery,Principal,Content,ContentLength,ContentSHA256,ContentType}
TypedResult[Output]{Output,ResponseRef,SecretUpdates,ResourceHealth}
ResourceHealthReport=ExplicitProviderAPIOrStableProviderErrorOnly;AbsenceIsNeverInferred
BindCall(CallOperation[Input,Output],CallHandler[Input,Output])(BoundOperation,error)
BindEnqueueDelivery(EnqueueOperation[Input],DeliveryHandler[Input])(BoundOperation,error)
BindStartOperationDelivery(StartOperation[Input],DeliveryHandler[Input])(BoundOperation,error)
HandlerErrorResult=PreserveResponseRefAndDescriptorScopedSecretUpdatesWithoutPayload
ProviderHealthOnSuccessOrError=PreserveExplicitResourceHealthWithoutInference
Call(context.Context,Gateway,CallOperation[Input,Output],Input)(Output,error)
CallWithContent(context.Context,Gateway,CallOperation[Input,Output],Input,io.Reader,int64,string,string)(Output,error)
Gateway.Call(context.Context,CallRequest)(CallResult,error)
Adapter.Descriptor()ProviderDescriptor
Adapter.Call(context.Context,CallRequest)(CallResult,error)
ConfigValidator.ValidateConfig(Connection)error
ConnectionTester.TestConnection(context.Context,TestConnectionRequest)(TestConnectionResult,error)
WebhookVerifier.VerifyWebhook(context.Context,VerifyWebhookRequest)(VerifiedWebhook,error)
OAuthAuthorizer.AuthorizationURL(OAuthAuthorizationRequest)(string,error)
OAuthAuthorizer.ExchangeAuthorizationCode(context.Context,OAuthCodeExchangeRequest)(OAuthTokens,error)
OAuthAuthorizationCapabilityProvider.OAuthAuthorizer()(OAuthAuthorizer,bool)
ResolveOAuthAuthorizer(Adapter)(OAuthAuthorizer,bool)
OAuthConnectionTestScopeProvider.OAuthConnectionTestScopes()([][]string,bool)
ResolveOAuthConnectionTestScopes(Adapter)([][]string,bool)
OAuthConnectionTestScopes=RegisteredSnapshot;AlternativesOR;MembersAND;NeverExpandAuthorization
OAuthOperationScopeProvider.OAuthOperationScopes(string)([][]string,bool)
ResolveOAuthOperationScopes(Adapter,string)([][]string,bool)
OAuthOperationScopes=RegisteredOperationsSnapshot;AlternativesOR;MembersAND;AbsenceNeverGrantsAccountAccess;CallerAuthorizationAndOperationEffectSeparate
OAuthOwnership=IntegrationSessionAuthorizationStatePKCEPersistence;ProviderTransportedProtocolOnly
OAuthCodeExchange=OnceOnly;UncertainResultsNeverBlindRetry
OAuthSecrets=StateCodeVerifierClientSecretAndTokensNeverSerialized
NoOptionalInvoker=Adapter.CallIsTheOnlyProviderOperationExecutionEntry
ErrorClassification=retryable,permanent,uncertain
NewProviderError(ErrorClassification,string,error)error
RetryableError(string,error)error
PermanentError(string,error)error
UncertainError(string,error)error
ErrorClassificationOf(error)(ErrorClassification,bool)
ProviderErrorCodeOf(error)(string,bool)
ProviderError.Error()=StableCodeOnly
ProviderError.Unwrap()=OriginalCause
UnclassifiedErrors=NeverInferredFromMessage
Retryable=EligibleOnlyAfterRuntimeIdempotencyPolicy
Uncertain=NeverBlindRetryRequiresReconciliation
ReliabilityContract={Effect,Idempotency,Reconciliation,Compensation}
ReliabilityContract.Validate(string)error
OperationEffect=read,reserve,write
IdempotencyStrategy=none,natural,provider_key
ProviderKeyIdempotency=PositiveKeyRetentionSeconds
ReconciliationMode=none,provider_lookup
ReconciliationOutcome=succeeded,failed,pending,not_found,unknown
Reconciler.Reconcile(context.Context,ReconcileRequest)(ReconcileResult,error)
ReconcileRequest.Validate()error
ReconcileResult.Validate()error
BackgroundProcessor.BackgroundTasks(Connection)[]BackgroundTaskDescriptor
BackgroundProcessor.ProcessBackground(context.Context,BackgroundRequest)(BackgroundResult,error)
BackgroundCapabilityProvider.BackgroundProcessor()(BackgroundProcessor,bool)
BackgroundTaskDescriptor.Validate()error
BackgroundRequest.Validate()error
BackgroundEvent.Validate()error
BackgroundCommit.Validate()error
BackgroundObservation.Validate()error
BackgroundProgress.Validate()error
BackgroundResult.Validate()error
BackgroundCleanupProcessor.CleanupBackground(context.Context,Connection,map[string]string,time.Time,Principal)(map[string]string,error)
BackgroundCleanupCapabilityProvider.BackgroundCleanupProcessor()(BackgroundCleanupProcessor,bool)
BackgroundExecution=ProviderOwnedStateSemanticsAndRuntimeOwnedPersistenceLeaseSecretsTransportAudit
BackgroundCommit=RuntimeExecutesOnlyAfterDurableStateAndEventCommit
BackgroundObservation=ProviderSourceFact;PositiveAggregateValue;HostAllowlistPersistenceOnly;DuplicateKeysRejected
BackgroundProgress=ProviderOwnedUserSafeInitializationSnapshot;HostPersistsSeparatelyFromOpaqueState;ProductLocalizesCanonicalPhaseAndUnit
StreamProcessor.Streams(Connection)[]StreamDescriptor
StreamProcessor.RunStream(context.Context,StreamRequest,StreamSink)error
StreamCapabilityProvider.StreamProcessor()(StreamProcessor,bool)
StreamSink.Commit(context.Context,StreamCheckpoint)error
StreamDescriptor.Validate()error
StreamRequest.Validate()error
StreamCheckpoint.Validate()error
StreamExecution=ProviderOwnedRemoteProtocolAndResourceClosure;IntegrationOwnedDurableStateLeaseFenceRetrySecretsTransportAndShutdown
StreamCommit=ProviderMustAwaitAtomicStateAndEventCommitBeforeAdvancingRemoteSequence
StreamCancellation=ProviderMustHonorContextAndReleaseEveryRemoteResourceBeforeReturn
CompensationMode=none,explicit,saga
CompensationTarget=DistinctTerminalIdempotentProviderReconcilableEnqueueWriteOperation
CompensationExecution=Adapter.CallViaCommittedOutbox
ProviderSchema.Validate()error
StartupActivationPolicy=manual,default_safe
DefaultSafeStartup=ExplicitProviderSchemaOnly,NoRequiredSecrets,AllRequiredConfigDefaulted
ProviderDescriptor.RequiresReconciler()bool
ConfigField{Key,Name,Description,Type,I18n,Required,Default,Validation,RequiredWith}
SecretField{Key,Name,Description,I18n,Required,CredentialKind,MaterialFormat,RotationPolicy,ExpiryPolicy,TestRequirement}
ConfigFieldType=text,email,integer,decimal,boolean,select,json
SecretCredentialKind=api_key,basic_auth_password,bearer_token,certificate,connection_string,database_password,generic_secret,identifier,oauth_client_secret,private_key,refresh_token,service_account,signing_secret
SecretMaterialFormat=opaque,text,json_object,pem,pem_or_opaque,pem_or_reference,uri_or_dsn
SecretRotationPolicy=manual,oauth_refresh
SecretExpiryPolicy=none,optional,required
SecretTestRequirement=optional,when_bound
NewProvider(ProviderSchema,...BoundOperation)(Adapter,error)
Registry.Register(Adapter)error
Registry.RegisterProviderSet(ProviderSet)error
RegistryRegistration=ValidatedDescriptorSnapshotAndExactOptionalCapabilitiesIncludingConfigValidator,ConnectionTester,WebhookVerifier,Reconciler,BackgroundProcessor,BackgroundCleanupProcessor,StreamProcessor
Registry.Freeze()
Registry.Provider(string,string)(Adapter,bool)
Registry.Descriptors()[]ProviderDescriptor
Registry.Providers()[]Adapter
Transport.RoundTripHTTP(context.Context,HTTPRequest)(HTTPResponse,error)
HTTPRequest.SecretHeaders=RuntimeInjectedImmediatelyBeforeDispatchAndNeverSerialized
HTTPRequest.SecretQuery=RuntimeInjectedImmediatelyBeforeDispatchAndNeverSerialized
HTTPRequest.SecretForm=RuntimeInjectedIntoURLEncodedBodyImmediatelyBeforeDispatchAndNeverSerialized
HTTPRequest.SecretJSON=RuntimeInjectedIntoTopLevelJSONObjectImmediatelyBeforeDispatchAndNeverSerialized
HTTPRequest.Content=SingleConsumerNonReplayableStream;ExactLengthAndSHA256Required;NeverSerializedOrPersisted
Transport.ExecuteSQL(context.Context,SQLRequest)(SQLResult,error)
SQLOperation=ping,query,exec
SMTPTransport.SendSMTP(context.Context,SMTPRequest)(SMTPResult,error)
SMTPRequest.SecretPassword=RuntimeInjectedImmediatelyBeforeDispatchAndNeverSerialized
MQTTTransport.ExecuteMQTT(context.Context,MQTTRequest)(MQTTResult,error)
MQTTRequest.SecretUsername,SecretPassword,SecretCertificate,SecretPrivateKey=RuntimeInjectedImmediatelyBeforeDispatchAndNeverSerialized
WebSocketTransport.OpenWebSocket(context.Context,WebSocketRequest)(WebSocketSession,error)
WebSocketRequest.SecretHeaders=RuntimeInjectedImmediatelyBeforeHandshakeAndNeverSerialized
WebSocketSession.Send(context.Context,WebSocketMessage)error
WebSocketSession.Receive(context.Context)(WebSocketMessage,error)
WebSocketSession.Close(context.Context,WebSocketClose)error
WebSocketClose=ProviderOwnedWireValidCodeAndBoundedUTF8Reason
WebSocketExecution=RuntimeOwnedDialingTLSRedirectsFrameLimitsDeadlinesSecretInjectionAndClosure;OpenContextOwnsSessionLifetime
FilesystemTransport.ExecuteFilesystem(context.Context,FilesystemRequest)(FilesystemResult,error)
FilesystemOperation=probe,read,write,delete
FilesystemExecution=RuntimeOwnedRootAndPathValidation,BoundedRead,DurableStagedWrite,Delete
ProcessTransport.StartProcess(context.Context,ProcessRequest)(ProcessSession,error)
ProcessSession.SendLine(context.Context,[]byte)error
ProcessSession.ReceiveLine(context.Context)([]byte,error)
ProcessSession.Close(context.Context)error
ProcessExecution=RuntimeOwnedExecutableAuthorization,ProcessCreation,BoundedMessages,Termination
ProviderSetFactory(Transport)(ProviderSet,error)
ProjectAdapterConstructor=New*Adapter(Transport)Adapter
RuntimeSecretResolution=AllReferencesResolvedBeforeAdapterInvocation
AdapterSecretMaterial=ProviderDescriptorSecretFieldsOnly
AdapterConnectionSecretRefs=ProviderDescriptorSecretFieldsOnly
AdapterSecretUpdates=ProviderDescriptorSecretFieldsOnly
`

func ComputedContractSHA256() string {
	structs := []any{
		DevelopmentTarget{}, DevelopmentProjection{},
		Connection{}, OAuthAuthorizationRequest{}, OAuthCodeExchangeRequest{}, OAuthTokens{}, Principal{}, CallRequest{}, CallResult{}, ResourceHealthReport{}, TestConnectionRequest{}, TestConnectionResult{}, VerifyWebhookRequest{}, WebhookSecurityEvidence{}, WebhookExternalIdentity{}, WebhookDeliveryReceipt{}, VerifiedWebhook{}, ProviderError{}, IdempotencyContract{}, CompensationContract{}, ReliabilityContract{}, ReconcileRequest{}, ReconcileResult{}, BackgroundTaskDescriptor{}, BackgroundRequest{}, BackgroundEvent{}, BackgroundCommit{}, BackgroundProgress{}, BackgroundResult{}, StreamDescriptor{}, StreamRequest{}, StreamCheckpoint{},
		DeliveryResult{}, OperationDescriptor{}, FieldLocalization{}, ConfigValidation{}, ConfigField{}, SecretField{}, ProviderSchema{}, ProviderDescriptor{}, ProviderSet{},
		HTTPRequest{}, HTTPResponse{}, SQLRequest{}, SQLResult{}, SMTPRequest{}, SMTPResult{}, MQTTRequest{}, MQTTResult{}, WebSocketRequest{}, WebSocketMessage{}, FilesystemRequest{}, FilesystemResult{}, ProcessRequest{},
	}
	var material strings.Builder
	material.WriteString(contractMaterial)
	for _, value := range structs {
		current := reflect.TypeOf(value)
		material.WriteString(current.Name())
		material.WriteByte('{')
		for index := 0; index < current.NumField(); index++ {
			if index > 0 {
				material.WriteByte(',')
			}
			field := current.Field(index)
			material.WriteString(field.Name)
			material.WriteByte(':')
			material.WriteString(field.Type.String())
			material.WriteByte(':')
			material.WriteString(field.Tag.Get("json"))
		}
		material.WriteString("}\n")
	}
	sum := sha256.Sum256([]byte(material.String()))
	return hex.EncodeToString(sum[:])
}

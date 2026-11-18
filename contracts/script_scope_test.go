package contracts_test

import (
	"testing"

	appversion "github.com/TokenTeam/iwut-api-proto/gen/go/app_center/v1/application_version"
	oauthclient "github.com/TokenTeam/iwut-api-proto/gen/go/app_center/v1/oauth_client"
	scriptdistribution "github.com/TokenTeam/iwut-api-proto/gen/go/app_center/v1/script_distribution"
	oauthdelegation "github.com/TokenTeam/iwut-api-proto/gen/go/auth_center/v1/oauth_delegation"
	oauthgrant "github.com/TokenTeam/iwut-api-proto/gen/go/auth_center/v1/oauth_grant"
	scopecatalog "github.com/TokenTeam/iwut-api-proto/gen/go/auth_center/v1/scope_catalog"
	scopemanagement "github.com/TokenTeam/iwut-api-proto/gen/go/auth_center/v1/scope_management"
	scriptscopesource "github.com/TokenTeam/iwut-api-proto/gen/go/auth_center/v1/script_scope_source"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestSourceProtocolHasNoPublicRouteOrCallerControlledAuthority(t *testing.T) {
	services := scriptscopesource.File_auth_center_v1_script_scope_source_script_scope_source_proto.Services()
	service := services.ByName("ScriptScopeSourceService")
	if service == nil || service.Methods().Len() != 2 {
		t.Fatal("unexpected source service methods")
	}
	for i := 0; i < service.Methods().Len(); i++ {
		method := service.Methods().Get(i)
		if proto.HasExtension(method.Options(), annotations.E_Http) {
			t.Fatalf("internal source method has HTTP annotation: %s", method.FullName())
		}
	}
	request := (&scriptscopesource.ApplyScopeSourceStateRequest{}).ProtoReflect().Descriptor()
	if request.Oneofs().Len() != 1 || request.Oneofs().Get(0).Fields().Len() != 2 {
		t.Fatal("one operation must target exactly one resource or content aggregate")
	}
	for _, name := range []protoreflect.Name{"source_service_id", "expected_revision", "actor_auth_id", "platform_enabled", "audience"} {
		if request.Fields().ByName(name) != nil {
			t.Fatalf("source request can supply protected authority field %s", name)
		}
	}
}

func TestSourceAvailabilityRequiresExplicitPresence(t *testing.T) {
	var absent, explicit scriptscopesource.ResourceSourceState
	if err := protojson.Unmarshal([]byte(`{}`), &absent); err != nil {
		t.Fatal(err)
	}
	if err := protojson.Unmarshal([]byte(`{"sourceRequestable":false,"sourceAvailable":false}`), &explicit); err != nil {
		t.Fatal(err)
	}
	if absent.SourceRequestable != nil || absent.SourceAvailable != nil {
		t.Fatal("absent source state acquired a default presence")
	}
	if explicit.SourceRequestable == nil || explicit.SourceAvailable == nil || explicit.GetSourceRequestable() || explicit.GetSourceAvailable() {
		t.Fatal("explicit false source state lost its presence")
	}
}

func TestSingleItemCreateRequiresExplicitZeroRevision(t *testing.T) {
	var absent, create scopemanagement.ChangeManagedScopeRequest
	if err := protojson.Unmarshal([]byte(`{}`), &absent); err != nil {
		t.Fatal(err)
	}
	if err := protojson.Unmarshal([]byte(`{"expectedRevision":"0"}`), &create); err != nil {
		t.Fatal(err)
	}
	if absent.ExpectedRevision != nil || create.ExpectedRevision == nil || create.GetExpectedRevision() != 0 {
		t.Fatal("create-if-absent revision is indistinguishable from missing input")
	}
}

func TestLegacyCatalogProjectionRetainsItsWireContract(t *testing.T) {
	definition := (&scopecatalog.ScopeDefinition{}).ProtoReflect().Descriptor()
	if definition.Fields().Len() != 2 || definition.Fields().ByName("name").Number() != 1 || definition.Fields().ByName("requestable").Number() != 2 {
		t.Fatal("legacy name/requestable projection changed")
	}
	snapshot := (&scopecatalog.GetScopeCatalogSnapshotResponse{}).ProtoReflect().Descriptor()
	for name, number := range map[protoreflect.Name]protoreflect.FieldNumber{"revision": 1, "generated_at": 2, "scopes": 3} {
		if snapshot.Fields().ByName(name).Number() != number {
			t.Fatalf("legacy snapshot field changed: %s", name)
		}
	}
	service := scopecatalog.File_auth_center_v1_scope_catalog_scope_catalog_proto.Services().ByName("ScopeCatalog")
	batch := service.Methods().ByName("BatchGetScopeDefinitions")
	if batch == nil || proto.HasExtension(batch.Options(), annotations.E_Http) {
		t.Fatal("batch catalog lookup must be native internal gRPC")
	}
}

func TestRuntimeBindsExactContentsAndSourceEvidence(t *testing.T) {
	runtime := (&oauthclient.RuntimeConfiguration{}).ProtoReflect().Descriptor()
	field := runtime.Fields().ByName("script_bindings")
	if field == nil || !field.IsList() {
		t.Fatal("runtime lost its content bindings")
	}
	for _, name := range []protoreflect.Name{"scope_name", "resource_ref", "version_id", "content_format", "digest", "byte_length", "source_revision", "target_digest"} {
		if field.Message().Fields().ByName(name) == nil {
			t.Fatalf("runtime binding missing %s", name)
		}
	}
	tuple := (&oauthclient.RuntimeVersion{}).ProtoReflect().Descriptor()
	if tuple.Fields().ByName("script_bindings_digest") == nil {
		t.Fatal("runtime comparison lacks exact content/source evidence")
	}
}

func TestExecutionRequestCarriesOnlyUntrustedTargetSelectors(t *testing.T) {
	request := (&oauthdelegation.IssueScriptExecutionContextRequest{}).ProtoReflect().Descriptor()
	if request.Fields().Len() != 4 {
		t.Fatal("unexpected execution selector fields")
	}
	for _, name := range []protoreflect.Name{"scope_name", "resource_ref", "version_id", "application_version_id"} {
		if request.Fields().ByName(name) == nil {
			t.Fatalf("missing exact execution selector %s", name)
		}
	}
	service := oauthdelegation.File_auth_center_v1_oauth_delegation_oauth_delegation_proto.Services().ByName("OAuthDelegationService")
	method := service.Methods().ByName("IssueScriptExecutionContext")
	if method == nil || proto.HasExtension(method.Options(), annotations.E_Http) {
		t.Fatal("execution proof must remain internal native gRPC")
	}
}

func TestOwnScriptBindingsHistoryUsesBoundedOwnGrantRequest(t *testing.T) {
	request := (&oauthgrant.ListOwnScriptBindingsRequest{}).ProtoReflect().Descriptor()
	if request.Fields().Len() != 3 || !request.Fields().ByName("page_size").HasPresence() {
		t.Fatal("history request must contain only own grant selectors and explicit page size")
	}
	if request.Fields().ByName("grant_id").JSONName() != "grant_id" {
		t.Fatal("HTTP path field and JSON binding must match")
	}
	response := (&oauthgrant.ListOwnScriptBindingsResponse{}).ProtoReflect().Descriptor()
	if response.Fields().Len() != 2 || !response.Fields().ByName("bindings").IsList() || response.Fields().ByName("next_cursor") == nil {
		t.Fatal("history must be a bounded bindings page with continuation")
	}
	service := oauthgrant.File_auth_center_v1_oauth_grant_oauth_grant_proto.Services().ByName("OAuthGrantService")
	method := service.Methods().ByName("ListOwnScriptBindings")
	if method == nil || !proto.HasExtension(method.Options(), annotations.E_Http) {
		t.Fatal("own-grant history requires a declared HTTP entry")
	}
	rule := proto.GetExtension(method.Options(), annotations.E_Http).(*annotations.HttpRule)
	if rule.GetPost() != "/v1/users/me/application-grants/{grant_id}:listScriptBindings" || rule.GetBody() != "*" {
		t.Fatal("own-grant history route changed")
	}
}

func TestManagedReadKeepsImmutableRegistrationEvidencePrivate(t *testing.T) {
	projection := (&scopemanagement.ManagedScopeItem{}).ProtoReflect().Descriptor()
	if projection.Fields().ByName("contract") != nil || projection.Fields().ByName("provider_evidence") != nil {
		t.Fatal("management read unexpectedly exposes immutable registration evidence")
	}
	registration := (&scopemanagement.RegisterScope{}).ProtoReflect().Descriptor()
	if registration.Fields().ByName("contract") == nil || registration.Fields().ByName("provider_evidence") == nil {
		t.Fatal("registration must still record its immutable evidence")
	}
}

func TestApplicationVersionWritesUseOnlyTypedScopeDeclarations(t *testing.T) {
	for _, c := range []struct {
		message proto.Message
		number  protoreflect.FieldNumber
		retired []protoreflect.FieldNumber
	}{
		{&appversion.CreateApplicationVersionRequest{}, 11, []protoreflect.FieldNumber{7, 8, 10}},
		{&appversion.DraftApplicationVersionReplacement{}, 10, []protoreflect.FieldNumber{6, 7, 9}},
	} {
		descriptor := c.message.ProtoReflect().Descriptor()
		scopes := descriptor.Fields().ByName("scopes")
		if scopes == nil || scopes.Number() != c.number || scopes.Message().Name() != "ApplicationScopeDeclarations" {
			t.Fatalf("%s: typed Scope declaration changed", descriptor.FullName())
		}
		for _, number := range c.retired {
			if !descriptor.ReservedRanges().Has(number) {
				t.Fatalf("%s: retired field %d is not reserved", descriptor.FullName(), number)
			}
		}
		for _, name := range []protoreflect.Name{"required_scopes", "optional_scopes", "script_references"} {
			if !descriptor.ReservedNames().Has(name) {
				t.Fatalf("%s: retired field name %s is not reserved", descriptor.FullName(), name)
			}
		}
	}
}

func TestScriptExecutionContentRemainsSeparateFromSessionDistribution(t *testing.T) {
	services := scriptdistribution.File_app_center_v1_script_distribution_script_distribution_proto.Services()
	execution := services.ByName("ScriptExecutionService")
	if execution == nil || execution.Methods().Len() != 1 {
		t.Fatal("expected a dedicated script execution service")
	}
	method := execution.Methods().ByName("GetScriptExecutionContent")
	if method == nil || proto.HasExtension(method.Options(), annotations.E_Http) {
		t.Fatal("proof-bound content read must remain internal native gRPC")
	}
	for _, name := range []protoreflect.Name{"ListPublishedScripts", "GetPublishedScriptContent", "ResolveApplicationScriptManifest", "GetApplicationScriptContent"} {
		method := services.ByName("ScriptDistributionService").Methods().ByName(name)
		if method == nil || !proto.HasExtension(method.Options(), annotations.E_Http) {
			t.Fatalf("existing Session distribution RPC lost its route: %s", name)
		}
	}
}

func TestSingleItemScopeManagementRoutes(t *testing.T) {
	service := scopemanagement.File_auth_center_v1_scope_management_scope_management_proto.Services().ByName("ScopeManagementService")
	for methodName, path := range map[protoreflect.Name]string{
		"GetManagedScope":          "/v1/scope-catalog/items:get",
		"ListManagedScopes":        "/v1/scope-catalog/items:list",
		"ChangeManagedScope":       "/v1/scope-catalog/items:change",
		"GetManagedScopeOperation": "/v1/scope-catalog/items/operations:get",
	} {
		method := service.Methods().ByName(methodName)
		if method == nil || !proto.HasExtension(method.Options(), annotations.E_Http) {
			t.Fatalf("scope management RPC has no HTTP route: %s", methodName)
		}
		rule := proto.GetExtension(method.Options(), annotations.E_Http).(*annotations.HttpRule)
		if rule.GetPost() != path || rule.GetBody() != "*" {
			t.Fatalf("scope management route changed: %s", methodName)
		}
	}
}

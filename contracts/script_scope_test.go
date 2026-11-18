package contracts_test

import (
	"testing"

	oauthclient "github.com/TokenTeam/iwut-api-proto/gen/go/app_center/v1/oauth_client"
	oauthdelegation "github.com/TokenTeam/iwut-api-proto/gen/go/auth_center/v1/oauth_delegation"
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

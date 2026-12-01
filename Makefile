# Reproducible Proto generation for the independent API repository.
#
# Toolchain the committed code was generated with (also embedded in every
# generated header, so a version mismatch makes `proto-check` fail):
#   protoc             3.21.12
#   protoc-gen-go      v1.36.10
#   protoc-gen-go-grpc v1.6.0
#   protoc-gen-go-http v2.9.2
#
# Generated files are committed next to their inputs: never hand-edit anything
# under gen/. The service repository consumes gen/ through a pinned submodule
# revision (ADR-006).

PROTOC ?= protoc
PROTOC_GEN_GO ?= protoc-gen-go
PROTOC_GEN_GO_GRPC ?= protoc-gen-go-grpc
PROTOC_GEN_GO_HTTP ?= protoc-gen-go-http

PROTO_ROOT := .
THIRD_PARTY := third_party
GEN_OUT := gen/go

PROTO_FILES := \
	app_center/v1/application_management_activity/application_management_activity.proto \
	app_center/v1/application_management_activity/error_reason.proto \
	app_center/v1/application_platform_query/application_platform_query.proto \
	app_center/v1/application_platform_query/error_reason.proto \
	app_center/v1/script_authoring/script_authoring.proto \
	app_center/v1/script_authoring/error_reason.proto \
	app_center/v1/script_distribution/script_distribution.proto \
	app_center/v1/script_distribution/error_reason.proto \
	app_center/v1/script_publication/script_publication.proto \
	app_center/v1/script_publication/error_reason.proto \
	app_center/v1/script_review/script_review.proto \
	app_center/v1/script_review/error_reason.proto \
	app_center/v1/script_version/script_version.proto \
	app_center/v1/script_resource/script_resource.proto \
	app_center/v1/script_query/script_query.proto \
	app_center/v1/script_query/error_reason.proto \
	app_center/v1/test_application_catalog/test_application_catalog.proto \
	app_center/v1/test_application_catalog/error_reason.proto \
	app_center/v1/tester_management/tester_management.proto \
	app_center/v1/tester_management/error_reason.proto \
	app_center/v1/application_archival/application_archival.proto \
	app_center/v1/application_archival/error_reason.proto \
	app_center/v1/application_management/application_management.proto \
	app_center/v1/application_management/error_reason.proto \
	app_center/v1/application_review_query/application_review_query.proto \
	app_center/v1/application_review_query/error_reason.proto \
	app_center/v1/application_profile_review_query/application_profile_review_query.proto \
	app_center/v1/application_profile_review_query/application_profile_review_workspace.proto \
	app_center/v1/application_profile_review_query/error_reason.proto \
	auth_center/v1/credential_management/credential_management.proto \
	auth_center/v3/email_account/email_account.proto \
	auth_center/v1/password_management/password_management.proto \
	auth_center/v1/password_login/password_login.proto \
	auth_center/v1/campus_certification/campus_certification.proto \
	auth_center/v1/application_user_storage/application_user_storage.proto \
	auth_center/v1/application_operations_permission/application_operations_permission.proto \
	auth_center/v1/application_permission_management/application_permission_management.proto \
	auth_center/v1/review_history_permission_management/review_history_permission_management.proto \
	auth_center/v1/profile_review_actor_handle/profile_review_actor_handle.proto \
	auth_center/v1/script_permission/script_permission.proto \
	auth_center/v1/managed_user_search/managed_user_search.proto \
	auth_center/v1/managed_user_search/managed_user_lookup.proto \
	auth_center/v1/managed_user_search/managed_user_directory_search.proto \
	auth_center/v1/managed_user_search/personnel_governance_table.proto \
	auth_center/v1/academic_year_policy/academic_year_policy.proto \
	auth_center/v1/script_scope/script_scope.proto \
	auth_center/v1/script_scope_source/script_scope_source.proto \
	auth_center/v1/script_scope_source/error_reason.proto \
	auth_center/v1/scope_management/scope_management.proto \
	app_center/v1/application_operations/application_operations.proto \
	app_center/v1/application_operations/error_reason.proto \
	app_center/v1/application_closure/application_closure.proto \
	app_center/v1/application_closure/error_reason.proto \
	auth_center/v1/application_close_reauth/application_close_reauth.proto \
	auth_center/v1/application_close_reauth/error_reason.proto \
	auth_center/v1/application_closure/application_closure.proto \
	auth_center/v1/application_closure/error_reason.proto \
	auth_center/v1/session_management/session_management.proto \
	auth_center/v1/developer_withdrawal/developer_withdrawal.proto \
	auth_center/v1/developer_management/developer_management.proto \
	auth_center/v1/account_closure/account_closure.proto \
	auth_center/v1/platform_administrator/platform_administrator.proto \
	auth_center/v1/platform_administrator/platform_administrator_roster.proto \
	auth_center/v1/account_management/account_management.proto \
	auth_center/v1/oauth_delegation/oauth_delegation.proto \
	auth_center/v1/oauth_grant/oauth_grant.proto \
	auth_center/v1/developer_application/developer_application.proto \
	auth_center/v1/email_login/email_login.proto \
	auth_center/v1/email_binding/email_binding.proto \
	auth_center/v1/reviewer_permission/reviewer_permission.proto \
	app_center/v1/application_admin_transfer/application_admin_transfer.proto \
	app_center/v1/application_admin_transfer/error_reason.proto \
	app_center/v1/account_owner_exit/account_owner_exit.proto \
	auth_center/v1/account_owner_exit/account_owner_exit.proto \
	app_center/v1/application_catalog/application_catalog.proto \
	app_center/v1/application_catalog/error_reason.proto \
	app_center/v1/runtime_resolution/runtime_resolution.proto \
	app_center/v1/runtime_resolution/error_reason.proto \
	app_center/v1/application_filter/application_filter.proto \
	app_center/v1/application_filter/error_reason.proto \
	app_center/v1/oauth_client/oauth_client_provider.proto \
	app_center/v1/oauth_client/oauth_client.proto \
	app_center/v1/oauth_client/error_reason.proto \
	app_center/v1/application_profile_review/application_profile_review.proto \
	app_center/v1/application_profile_review/error_reason.proto \
	app_center/v1/application_profile_revision/application_profile_revision.proto \
	app_center/v1/application_profile_revision/error_reason.proto \
	app_center/v1/catalog/catalog.proto \
	app_center/v1/catalog/error_reason.proto \
	app_center/v1/tester_membership/tester_membership.proto \
	app_center/v1/tester_membership/error_reason.proto \
	app_center/v1/application_publication/application_publication.proto \
	app_center/v1/application_publication/error_reason.proto \
	app_center/v1/tester_join_link/tester_join_link.proto \
	app_center/v1/tester_join_link/error_reason.proto \
	auth_center/v1/identity/identity.proto \
	auth_center/v1/user_profile/user_profile.proto \
	auth_center/v1/authentication/authentication.proto \
	app_center/v1/application/application.proto \
	app_center/v1/application/error_reason.proto \
	app_center/v1/application_review/application_review.proto \
	app_center/v1/application_review/error_reason.proto \
	app_center/v1/application_version/application_version.proto \
	app_center/v1/application_version/error_reason.proto \
	auth_center/v1/developer_status/developer_status.proto \
	auth_center/v1/developer_status/error_reason.proto \
	auth_center/v1/scope_catalog/scope_catalog.proto \
	auth_center/v1/scope_catalog/error_reason.proto \
	auth_center/v1/system_principal/system_principal.proto \
	auth_center/v1/system_principal/error_reason.proto

HTTP_PROTO_FILES := \
	app_center/v1/application_management_activity/application_management_activity.proto \
	app_center/v1/application_management_activity/error_reason.proto \
	app_center/v1/application_platform_query/application_platform_query.proto \
	app_center/v1/script_authoring/script_authoring.proto \
	app_center/v1/script_authoring/error_reason.proto \
	app_center/v1/script_distribution/script_distribution.proto \
	app_center/v1/script_distribution/error_reason.proto \
	app_center/v1/script_publication/script_publication.proto \
	app_center/v1/script_publication/error_reason.proto \
	app_center/v1/script_review/script_review.proto \
	app_center/v1/script_review/error_reason.proto \
	app_center/v1/script_version/script_version.proto \
	app_center/v1/script_resource/script_resource.proto \
	app_center/v1/script_query/script_query.proto \
	app_center/v1/script_query/error_reason.proto \
	app_center/v1/test_application_catalog/test_application_catalog.proto \
	app_center/v1/test_application_catalog/error_reason.proto \
	app_center/v1/tester_management/tester_management.proto \
	app_center/v1/tester_management/error_reason.proto \
	app_center/v1/application_archival/application_archival.proto \
	app_center/v1/application_archival/error_reason.proto \
	app_center/v1/application_management/application_management.proto \
	app_center/v1/application_management/error_reason.proto \
	app_center/v1/application_review_query/application_review_query.proto \
	app_center/v1/application_review_query/error_reason.proto \
	app_center/v1/application_profile_review_query/application_profile_review_query.proto \
	app_center/v1/application_profile_review_query/application_profile_review_workspace.proto \
	app_center/v1/application_profile_review_query/error_reason.proto \
	auth_center/v1/credential_management/credential_management.proto \
	auth_center/v3/email_account/email_account.proto \
	auth_center/v1/password_management/password_management.proto \
	auth_center/v1/password_login/password_login.proto \
	auth_center/v1/campus_certification/campus_certification.proto \
	auth_center/v1/application_user_storage/application_user_storage.proto \
	auth_center/v1/application_operations_permission/application_operations_permission.proto \
	auth_center/v1/application_permission_management/application_permission_management.proto \
	auth_center/v1/review_history_permission_management/review_history_permission_management.proto \
	auth_center/v1/script_permission/script_permission.proto \
	auth_center/v1/managed_user_search/managed_user_search.proto \
	auth_center/v1/managed_user_search/managed_user_lookup.proto \
	auth_center/v1/managed_user_search/managed_user_directory_search.proto \
	auth_center/v1/managed_user_search/personnel_governance_table.proto \
	auth_center/v1/academic_year_policy/academic_year_policy.proto \
	auth_center/v1/scope_management/scope_management.proto \
	app_center/v1/application_operations/application_operations.proto \
	app_center/v1/application_operations/error_reason.proto \
	app_center/v1/application_closure/application_closure.proto \
	app_center/v1/application_closure/error_reason.proto \
	auth_center/v1/application_close_reauth/application_close_reauth.proto \
	auth_center/v1/application_close_reauth/error_reason.proto \
	auth_center/v1/session_management/session_management.proto \
	auth_center/v1/developer_withdrawal/developer_withdrawal.proto \
	auth_center/v1/developer_management/developer_management.proto \
	auth_center/v1/account_closure/account_closure.proto \
	auth_center/v1/platform_administrator/platform_administrator.proto \
	auth_center/v1/platform_administrator/platform_administrator_roster.proto \
	auth_center/v1/account_management/account_management.proto \
	auth_center/v1/oauth_grant/oauth_grant.proto \
	app_center/v1/oauth_client/oauth_client.proto \
	app_center/v1/oauth_client/error_reason.proto \
	auth_center/v1/developer_application/developer_application.proto \
	auth_center/v1/email_login/email_login.proto \
	auth_center/v1/email_binding/email_binding.proto \
	auth_center/v1/reviewer_permission/reviewer_permission.proto \
	app_center/v1/application_admin_transfer/application_admin_transfer.proto \
	app_center/v1/application_admin_transfer/error_reason.proto \
	app_center/v1/application_catalog/application_catalog.proto \
	app_center/v1/application_catalog/error_reason.proto \
	app_center/v1/runtime_resolution/runtime_resolution.proto \
	app_center/v1/runtime_resolution/error_reason.proto \
	app_center/v1/application_filter/application_filter.proto \
	app_center/v1/application_filter/error_reason.proto \
	app_center/v1/oauth_client/oauth_client.proto \
	app_center/v1/oauth_client/error_reason.proto \
	app_center/v1/application_profile_review/application_profile_review.proto \
	app_center/v1/application_profile_review/error_reason.proto \
	app_center/v1/application_profile_revision/application_profile_revision.proto \
	app_center/v1/application_profile_revision/error_reason.proto \
	app_center/v1/catalog/catalog.proto \
	app_center/v1/catalog/error_reason.proto \
	app_center/v1/tester_membership/tester_membership.proto \
	app_center/v1/tester_membership/error_reason.proto \
	app_center/v1/application_publication/application_publication.proto \
	app_center/v1/application_publication/error_reason.proto \
	app_center/v1/tester_join_link/tester_join_link.proto \
	app_center/v1/tester_join_link/error_reason.proto \
	auth_center/v1/authentication/authentication.proto \
	auth_center/v1/user_profile/user_profile.proto \
	app_center/v1/application/application.proto \
	app_center/v1/application/error_reason.proto \
	app_center/v1/application_review/application_review.proto \
	app_center/v1/application_review/error_reason.proto \
	app_center/v1/application_version/application_version.proto \
	app_center/v1/application_version/error_reason.proto

GENERATED_DIRS := \
	app_center/v1/application_management_activity \
	app_center/v1/application_platform_query \
	app_center/v1/script_authoring \
	app_center/v1/script_distribution \
	app_center/v1/script_publication \
	app_center/v1/script_review \
	app_center/v1/script_version \
	app_center/v1/script_resource \
	app_center/v1/script_query \
	app_center/v1/tester_management \
	app_center/v1/application_archival \
	app_center/v1/application_management \
	app_center/v1/application_review_query \
	app_center/v1/application_profile_review_query \
	auth_center/v1/credential_management \
	auth_center/v3/email_account \
	auth_center/v1/password_management \
	auth_center/v1/password_login \
	auth_center/v1/campus_certification \
	auth_center/v1/application_user_storage \
	auth_center/v1/application_operations_permission \
	auth_center/v1/application_permission_management \
	auth_center/v1/review_history_permission_management \
	auth_center/v1/profile_review_actor_handle \
	auth_center/v1/script_permission \
	auth_center/v1/managed_user_search \
	auth_center/v1/academic_year_policy \
	auth_center/v1/script_scope \
	auth_center/v1/script_scope_source \
	auth_center/v1/scope_management \
	app_center/v1/application_operations \
	app_center/v1/application_closure \
	auth_center/v1/application_close_reauth \
	auth_center/v1/application_closure \
	auth_center/v1/session_management \
	auth_center/v1/developer_withdrawal \
	auth_center/v1/developer_management \
	app_center/v1/account_owner_exit \
	auth_center/v1/account_owner_exit \
	auth_center/v1/account_closure \
	auth_center/v1/platform_administrator \
	auth_center/v1/oauth_grant \
	auth_center/v1/oauth_delegation \
	app_center/v1/oauth_client \
	auth_center/v1/developer_application \
	auth_center/v1/email_login \
	auth_center/v1/email_binding \
	auth_center/v1/reviewer_permission \
	app_center/v1/application_admin_transfer \
	app_center/v1/application_catalog \
	app_center/v1/runtime_resolution \
	app_center/v1/application_filter \
	app_center/v1/application_profile_review \
	app_center/v1/application_profile_revision \
	app_center/v1/catalog \
	app_center/v1/tester_membership \
	app_center/v1/tester_join_link \
	app_center/v1/application_publication \
	auth_center/v1/identity \
	auth_center/v1/user_profile \
	auth_center/v1/authentication \
	app_center/v1/application \
	app_center/v1/application_review \
	app_center/v1/application_version \
	auth_center/v1/developer_status \
	auth_center/v1/scope_catalog \
	auth_center/v1/system_principal

.PHONY: proto-gen
proto-gen:
	$(PROTOC) -I $(PROTO_ROOT) -I $(THIRD_PARTY) \
		--go_out=paths=source_relative:$(GEN_OUT) \
		--go-grpc_out=paths=source_relative:$(GEN_OUT) \
		$(PROTO_FILES)
	$(PROTOC) -I $(PROTO_ROOT) -I $(THIRD_PARTY) \
		--go-http_out=paths=source_relative:$(GEN_OUT) \
		$(HTTP_PROTO_FILES)

.PHONY: proto-tools
proto-tools:
	@command -v $(PROTOC) >/dev/null || { echo "missing $(PROTOC)"; exit 1; }
	@command -v $(PROTOC_GEN_GO) >/dev/null || { echo "missing $(PROTOC_GEN_GO)"; exit 1; }
	@command -v $(PROTOC_GEN_GO_GRPC) >/dev/null || { echo "missing $(PROTOC_GEN_GO_GRPC)"; exit 1; }
	@command -v $(PROTOC_GEN_GO_HTTP) >/dev/null || { echo "missing $(PROTOC_GEN_GO_HTTP)"; exit 1; }
	@echo "protoc:              $$($(PROTOC) --version)"
	@echo "protoc-gen-go:       $$($(PROTOC_GEN_GO) --version)"
	@echo "protoc-gen-go-grpc:  $$($(PROTOC_GEN_GO_GRPC) --version)"
	@echo "protoc-gen-go-http:  $$($(PROTOC_GEN_GO_HTTP) --version)"

# proto-check regenerates the managed Proto files into a throwaway directory with
# the same arguments as proto-gen and requires the committed output to match
# byte-for-byte. Because generated headers embed the protoc/plugin versions,
# this also fails when the installed toolchain differs from the committed one.
# It never writes into the repository.
.PHONY: proto-check
proto-check: proto-tools
	@tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp"' EXIT; \
	$(PROTOC) -I $(PROTO_ROOT) -I $(THIRD_PARTY) \
		--go_out=paths=source_relative:$$tmp \
		--go-grpc_out=paths=source_relative:$$tmp \
		$(PROTO_FILES) || exit 1; \
	$(PROTOC) -I $(PROTO_ROOT) -I $(THIRD_PARTY) \
		--go-http_out=paths=source_relative:$$tmp \
		$(HTTP_PROTO_FILES) || exit 1; \
	failed=0; \
	for dir in $(GENERATED_DIRS); do \
		if ! diff -ru "$(GEN_OUT)/$$dir" "$$tmp/$$dir"; then failed=1; fi; \
	done; \
	if [ "$$failed" -ne 0 ]; then \
		echo ""; \
		echo "proto-check FAILED: generated code drifted from one or more managed packages."; \
		echo "Run 'make proto-gen' and commit the regenerated files."; \
		exit 1; \
	fi; \
	echo "proto-check OK: managed generated packages match $(PROTO_FILES)"

package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 911 orders the organization audit log's lines by workspace, as a
// reading narrowed to one workspace reads them (organization_audit_workspace_scope.go):
// newest first, from the cursor on. Without it such a reading went through
// the organization's lines newest first, its page reads and its workspaces'
// updates among them, until it had a window of that workspace's — through
// the whole log when the workspace had fewer. One order holds every line of
// a workspace, for the organization's owner and compliance admins; the other
// only those its owner reads, without page reads and edits, which are most
// of a log. Its conditions are written as organizationAuditScopeConditions
// writes a workspace owner's, for SQLite to take the order for that reading.

const (
	organizationAuditWorkspaceOrderIndex      = "idx_leafen_organization_audit_workspace_order"
	organizationAuditWorkspaceOwnerOrderIndex = "idx_leafen_organization_audit_workspace_owner_order"
)

func ensureNativeOrganizationAuditWorkspaceOrderSchema(app core.App) error {
	for _, statement := range []string{
		"CREATE INDEX `" + organizationAuditWorkspaceOrderIndex + "` ON `leafen_organization_audit_events` " +
			"(`organization_id`, `workspace_id`, `created`, `id`)",
		"CREATE INDEX `" + organizationAuditWorkspaceOwnerOrderIndex + "` ON `leafen_organization_audit_events` " +
			"(`organization_id`, `workspace_id`, `created`, `id`) " +
			"WHERE `action` NOT GLOB 'content.read*' AND `action` NOT GLOB 'workspace.activity.*'",
	} {
		if _, err := app.DB().NewQuery(statement).Execute(); err != nil {
			return err
		}
	}
	return validateNativeOrganizationAuditWorkspaceOrderSchema(app)
}

func validateNativeOrganizationAuditWorkspaceOrderSchema(app core.App) error {
	var indexes int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM sqlite_master
		WHERE [[type]] = 'index' AND [[tbl_name]] = 'leafen_organization_audit_events'
			AND [[name]] IN ('` + organizationAuditWorkspaceOrderIndex + `', '` + organizationAuditWorkspaceOwnerOrderIndex + `')`).Row(&indexes); err != nil {
		return err
	}
	if indexes != 2 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}

package app

import (
	"errors"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 901 lets the sign-in log say a browser came in by an agent's
// approval (agent_sign_in_requests.go) rather than by a code: the ways
// leafen_auth_audit_events takes are SQLite's own check, so the table is
// made again with 'agent_sign_in' among them, every row it held copied over
// in the same transaction, and its indexes and the instance report's
// counting triggers made again as they were (the copy fires no trigger and
// the drop fires none, so the report's count stays). The start keeps the
// data as it was before, in backups/migrations
// (schema_migration_recovery.go).

func ensureNativeAuthAuditAgentSignInSchema(app core.App) error {
	for _, statement := range []string{
		"CREATE TABLE `leafen_auth_audit_events_next` (" +
			"`id` TEXT PRIMARY KEY NOT NULL CHECK (length(`id`) = 28 AND substr(`id`, 1, 4) = 'laa_'), " +
			"`owner_id` TEXT REFERENCES `users` (`id`) ON DELETE SET NULL, " +
			"`target_email` TEXT NOT NULL DEFAULT '' CHECK (length(`target_email`) <= 254), " +
			"`method` TEXT NOT NULL CHECK (`method` IN (" +
			"'password_signup', 'password_signin', 'oauth_signin', 'mfa_totp', 'mfa_recovery', 'saml_signin', " +
			"'passkey_signin', 'device_code', 'agent_sign_in', 'invitation_join', 'setup')), " +
			"`phase` TEXT NOT NULL CHECK (`phase` IN ('request', 'verify')), " +
			"`outcome` TEXT NOT NULL CHECK (`outcome` IN ('success', 'failure')), " +
			"`reason_code` TEXT NOT NULL DEFAULT '' CHECK (length(`reason_code`) <= 64), " +
			"`diagnostic_reference` TEXT NOT NULL CHECK (length(`diagnostic_reference`) = 22 " +
			"AND substr(`diagnostic_reference`, 1, 3) = 'LF-' AND substr(`diagnostic_reference`, 16, 1) = '-'), " +
			"`user_agent` TEXT NOT NULL DEFAULT '' CHECK (length(`user_agent`) <= 512), " +
			"`ip` TEXT NOT NULL DEFAULT '' CHECK (length(`ip`) <= 64), " +
			"`occurred_at` INTEGER NOT NULL, " +
			"`reason_status` INTEGER NOT NULL DEFAULT 0 CHECK (`reason_status` BETWEEN 0 AND 599))",
		"INSERT INTO `leafen_auth_audit_events_next` (`id`, `owner_id`, `target_email`, `method`, `phase`, `outcome`, " +
			"`reason_code`, `diagnostic_reference`, `user_agent`, `ip`, `occurred_at`, `reason_status`) " +
			"SELECT `id`, `owner_id`, `target_email`, `method`, `phase`, `outcome`, `reason_code`, `diagnostic_reference`, " +
			"`user_agent`, `ip`, `occurred_at`, `reason_status` FROM `leafen_auth_audit_events`",
		"DROP TABLE `leafen_auth_audit_events`",
		"ALTER TABLE `leafen_auth_audit_events_next` RENAME TO `leafen_auth_audit_events`",
		"CREATE INDEX `leafen_auth_audit_owner_history_idx` ON `leafen_auth_audit_events` (`owner_id`, `occurred_at` DESC, `id` DESC)",
		"CREATE INDEX `leafen_auth_audit_target_history_idx` ON `leafen_auth_audit_events` (`target_email`, `occurred_at` DESC, `id` DESC)",
		"CREATE INDEX `leafen_auth_audit_time_idx` ON `leafen_auth_audit_events` (`occurred_at` DESC, `id` DESC)",
		"CREATE TRIGGER `leafen_instance_report_auth_activity_insert` AFTER INSERT ON `leafen_auth_audit_events` BEGIN " +
			"UPDATE `leafen_instance_report_authority` SET `revision` = `revision` + 1, `auth_activity_count` = `auth_activity_count` + 1, " +
			"`updated_at` = unixepoch('now') * 1000 WHERE `id` = 'current'; END",
		"CREATE TRIGGER `leafen_instance_report_auth_activity_delete` AFTER DELETE ON `leafen_auth_audit_events` BEGIN " +
			"UPDATE `leafen_instance_report_authority` SET `revision` = `revision` + 1, `auth_activity_count` = `auth_activity_count` - 1, " +
			"`updated_at` = unixepoch('now') * 1000 WHERE `id` = 'current'; END",
	} {
		if _, err := app.DB().NewQuery(statement).Execute(); err != nil {
			return err
		}
	}
	return validateNativeAuthAuditAgentSignInSchema(app)
}

func validateNativeAuthAuditAgentSignInSchema(app core.App) error {
	var table string
	var others int
	if err := app.DB().NewQuery("SELECT COALESCE((SELECT `sql` FROM `sqlite_master` WHERE `type` = 'table' AND `name` = 'leafen_auth_audit_events'), '')").
		Row(&table); err != nil {
		return err
	}
	if err := app.DB().NewQuery("SELECT COUNT(*) FROM `sqlite_master` WHERE `tbl_name` = 'leafen_auth_audit_events' AND `name` IN " +
		"('leafen_auth_audit_owner_history_idx', 'leafen_auth_audit_target_history_idx', 'leafen_auth_audit_time_idx', " +
		"'leafen_instance_report_auth_activity_insert', 'leafen_instance_report_auth_activity_delete')").Row(&others); err != nil {
		return err
	}
	if !strings.Contains(table, "'agent_sign_in'") || !strings.Contains(table, "`reason_status`") || others != 5 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}

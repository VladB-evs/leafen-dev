package app

import (
	"errors"
	"fmt"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 903 keeps invitations' codes as invitation_codes_at_rest.go
// says: each code an invitation by name, an email invitation's sign-up
// token, and a workspace's or teamspace's invite link kept as it was becomes
// its hash, in the column renamed token_hash, and the code is sealed beside
// it where the screen still copies its link — a waiting invitation by name,
// an invite link that is on, every sign-up token — so every invitation and
// link works and copies as before. A server that has never sealed anything
// and holds no such invitation makes no key. Going back to the version
// before it is going back to the copy of the data taken before the
// migration ran (schema_migration_recovery.go), which keeps the codes as
// they were; a restore of a backup made before it runs it again on start.

const (
	nativeInvitationCodesAtRestVersion = 903
	nativeInvitationCodesAtRestName    = "native_invitation_codes_at_rest"
)

// invitationCodeTables are the tables migration 903 turns, each with the
// column that names a row and which of its rows keep a seal.
var invitationCodeTables = []struct {
	table  string
	key    string
	sealed string
}{
	{"leafen_workspace_name_invitations", "id", "[[status]] = 'pending'"},
	{"leafen_signup_invitations", "token", "1"},
	{"leafen_workspace_invite_links", "workspace_id", "[[enabled]] = 1"},
	{"leafen_teamspace_invite_links", "teamspace_id", "[[enabled]] = 1"},
}

func ensureNativeInvitationCodesAtRestSchema(app core.App) error {
	for _, kind := range invitationCodeTables {
		if _, err := app.DB().NewQuery(`ALTER TABLE {{` + kind.table + `}}
			ADD COLUMN [[token_cipher]] TEXT NOT NULL DEFAULT ''`).Execute(); err != nil {
			return err
		}
	}
	for _, kind := range invitationCodeTables {
		rows := []struct {
			Key   string `db:"row_key"`
			Token string `db:"token"`
			Seal  bool   `db:"seal"`
		}{}
		if err := app.DB().NewQuery(`SELECT [[` + kind.key + `]] AS [[row_key]], [[token]], (` + kind.sealed + `) AS [[seal]]
			FROM {{` + kind.table + `}}`).All(&rows); err != nil {
			return err
		}
		codes := []string{}
		for _, row := range rows {
			if row.Seal {
				codes = append(codes, row.Token)
			}
		}
		seals, err := sealInvitationCodes(app, codes)
		if err != nil {
			return err
		}
		for _, row := range rows {
			sealed := ""
			if row.Seal {
				sealed, seals = seals[0], seals[1:]
			}
			if _, err := app.DB().NewQuery(`UPDATE {{` + kind.table + `}} SET [[token]] = {:hash}, [[token_cipher]] = {:sealed}
				WHERE [[` + kind.key + `]] = {:key}`).
				Bind(dbx.Params{"hash": invitationCodeHash(row.Token), "sealed": sealed, "key": row.Key}).Execute(); err != nil {
				return err
			}
		}
		if _, err := app.DB().NewQuery(`ALTER TABLE {{` + kind.table + `}} RENAME COLUMN [[token]] TO [[token_hash]]`).Execute(); err != nil {
			return err
		}
	}
	return validateNativeInvitationCodesAtRestSchema(app)
}

// validateNativeInvitationCodesAtRestSchema holds each table to a code's hash
// and its seal, with no column left for the code itself.
func validateNativeInvitationCodesAtRestSchema(app core.App) error {
	for _, kind := range invitationCodeTables {
		columns := []string{}
		if err := app.DB().NewQuery(`SELECT [[name]] FROM pragma_table_info({:table})
			WHERE [[name]] IN ('token', 'token_hash', 'token_cipher') ORDER BY [[name]]`).
			Bind(dbx.Params{"table": kind.table}).Column(&columns); err != nil {
			return err
		}
		if fmt.Sprint(columns) != "[token_cipher token_hash]" {
			return errors.New(errorCodeSchemaMigrationHistoryInvalid)
		}
	}
	return nil
}

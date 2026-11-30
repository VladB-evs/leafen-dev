package app

import (
	"encoding/hex"
	"encoding/json"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The server's backup key wrapped anew (scheduled_backup_protection.go),
// always under backupProtectionMu: the protection's routes write the wrap
// alone, and a save of the schedule that gives a password writes it in the
// same write that turns backups on or moves them, so a backup run (which
// reads the row under the same lock) never finds them on before the key
// that seals them exists — a run that did wrote its snapshot unsealed.

// scheduledBackupKeyWrapped is the server's backup key sealed for its row,
// and the record of what wraps it, as the row is to hold them.
type scheduledBackupKeyWrapped struct {
	MasterCipher string
	Record       string
}

// wrappedScheduledBackupKey is the backup key the row holds, wrapped by one
// way anew, making the key the first time; given "" drops that way while
// another remains. Nothing already sealed is sealed again.
func wrappedScheduledBackupKey(app core.App, stored storedScheduledBackup, by, given string) (scheduledBackupKeyWrapped, error) {
	secret, err := scheduledBackupSecretOf(app, stored)
	if err != nil {
		return scheduledBackupKeyWrapped{}, err
	}
	master, record := secret.Master, scheduledBackupKeyRecord{}
	if secret.Record != nil {
		record = *secret.Record
	}
	if len(master) == 0 {
		if given == "" {
			return scheduledBackupKeyWrapped{}, errBackupProtectionLast
		}
		if master, record, err = newScheduledBackupMaster(); err != nil {
			return scheduledBackupKeyWrapped{}, err
		}
	}
	wraps := []scheduledBackupKeyWrap{}
	for _, wrap := range record.Wraps {
		if wrap.By != by {
			wraps = append(wraps, wrap)
		}
	}
	if given != "" {
		wrap, err := wrapScheduledBackupKey(master, record.ID, by, given)
		if err != nil {
			return scheduledBackupKeyWrapped{}, err
		}
		wraps = append(wraps, wrap)
	}
	if len(wraps) == 0 {
		return scheduledBackupKeyWrapped{}, errBackupProtectionLast
	}
	record.Wraps = wraps
	masterCipher, err := encryptAdministratorSetting(app, cipherScheduledBackup, hex.EncodeToString(master))
	if err != nil {
		return scheduledBackupKeyWrapped{}, err
	}
	encoded, err := json.Marshal(record)
	if err != nil {
		return scheduledBackupKeyWrapped{}, err
	}
	return scheduledBackupKeyWrapped{MasterCipher: masterCipher, Record: string(encoded)}, nil
}

// rewrapScheduledBackupKey sets the server's backup key's wrap by one way,
// making the key the first time; given "" drops that way while another
// remains.
func rewrapScheduledBackupKey(app core.App, by, given string) error {
	backupProtectionMu.Lock()
	defer backupProtectionMu.Unlock()
	stored, err := loadScheduledBackup(app)
	if err != nil {
		return err
	}
	wrapped, err := wrappedScheduledBackupKey(app, stored, by, given)
	if err != nil {
		return err
	}
	_, err = app.DB().NewQuery(`
		UPDATE {{leafen_scheduled_backups}} SET [[backup_master_cipher]] = {:master}, [[backup_key_record]] = {:record},
			[[revision]] = [[revision]] + 1
		WHERE [[id]] = 'default'
	`).Bind(dbx.Params{"master": wrapped.MasterCipher, "record": wrapped.Record}).Execute()
	return err
}

// saveScheduledBackupRow writes a save of the schedule (query, with params,
// on the row at revision): with a password given, the backup key wrapped by
// it in the same write; with the password cleared, that wrap dropped. The
// query sets the key's two columns from wrapKey, master and record.
func saveScheduledBackupRow(app core.App, query string, params dbx.Params, revision int, password string, clearPassword bool) error {
	backupProtectionMu.Lock()
	defer backupProtectionMu.Unlock()
	params["wrapKey"], params["master"], params["record"] = false, "", ""
	if password != "" || clearPassword {
		// The key wrapped is the one the row holds at the revision the
		// save was made on; any change to it moves the revision.
		stored, err := loadScheduledBackup(app)
		if err != nil {
			return err
		}
		if stored.Revision != revision {
			return errScheduledBackupConflict
		}
		wrapped, err := wrappedScheduledBackupKey(app, stored, scheduledBackupWrapPassword, password)
		if err != nil {
			return err
		}
		params["wrapKey"], params["master"], params["record"] = true, wrapped.MasterCipher, wrapped.Record
	}
	result, err := app.DB().NewQuery(query).Bind(params).Execute()
	if err != nil {
		return err
	}
	if changed, err := result.RowsAffected(); err != nil || changed != 1 {
		if err == nil {
			err = errScheduledBackupConflict
		}
		return err
	}
	return nil
}

// scheduledBackupToRun is the row as a backup run reads it, with what seals
// what it writes or why nothing may.
type scheduledBackupToRun struct {
	schedule  storedScheduledBackup
	secret    scheduledBackupSecret
	secretErr error
}

// loadScheduledBackupToRun reads the row and its sealing secret together
// under the protection's lock: a key being wrapped is waited for, so a run
// that starts meanwhile seals with it.
func loadScheduledBackupToRun(app core.App) (scheduledBackupToRun, error) {
	backupProtectionMu.Lock()
	defer backupProtectionMu.Unlock()
	schedule, err := loadScheduledBackup(app)
	if err != nil {
		return scheduledBackupToRun{}, err
	}
	secret, secretErr := sealingBackupSecretOf(app, schedule)
	return scheduledBackupToRun{schedule: schedule, secret: secret, secretErr: secretErr}, nil
}

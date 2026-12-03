package app

import (
	"net/http"
	"strconv"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A backup schedule that can't be saved is refused naming its field and what
// it takes, in the message and the answer's fields, as other refusals are
// (2026-12-02: turning backups on with no folder said only "The backup
// schedule is not valid.", and an agent couldn't tell what to add).

// scheduledBackupInputFault is the first field of a schedule that can't be
// saved, what it takes, and whether it was left out; "" when it can.
func scheduledBackupInputFault(input administratorScheduledBackupInput, wanted storedScheduledBackup) (field, takes string, missing bool) {
	upTo := func(limit int) string { return "at most " + strconv.Itoa(limit) + " characters" }
	switch {
	case input.Target != scheduledBackupTargetFolder && input.Target != scheduledBackupTargetWebDAV && input.Target != scheduledBackupTargetS3:
		return "target", `"folder", "webdav" or "s3"`, false
	case input.IntervalHours < 1 || input.IntervalHours > maxScheduledBackupIntervalHours:
		return "intervalHours", "hours between backups, 1 to " + strconv.Itoa(maxScheduledBackupIntervalHours) + " (24 is every day)", input.IntervalHours == 0
	case input.Keep < 1 || input.Keep > maxScheduledBackupKeep:
		return "keep", "how many backups to keep, 1 to " + strconv.Itoa(maxScheduledBackupKeep), input.Keep == 0
	case input.Enabled && !wanted.targetSet():
		switch input.Target {
		case scheduledBackupTargetWebDAV:
			return "webdavUrl", "the WebDAV folder's address, to turn backups on", true
		case scheduledBackupTargetS3:
			if input.S3Endpoint == "" {
				return "s3Endpoint", "the S3 storage's address, to turn backups on", true
			}
			return "s3Bucket", "the S3 bucket's name, to turn backups on", true
		}
		takes := "the folder on the server to back up to, its full path, to turn backups on"
		if container := scheduledBackupContainerFolder(); container != "" {
			takes += " (" + container + " in this server's container)"
		}
		return "folder", takes, true
	case len(input.Folder) > maxScheduledBackupFolderLength:
		return "folder", upTo(maxScheduledBackupFolderLength), false
	case len(input.WebDAVURL) > maxScheduledBackupWebDAVURLLength:
		return "webdavUrl", upTo(maxScheduledBackupWebDAVURLLength), false
	case len(input.WebDAVUsername) > maxScheduledBackupWebDAVUsernameLength:
		return "webdavUsername", upTo(maxScheduledBackupWebDAVUsernameLength), false
	case len(input.WebDAVPassword) > maxScheduledBackupPasswordLength:
		return "webdavPassword", upTo(maxScheduledBackupPasswordLength), false
	case len(input.S3Endpoint) > maxScheduledBackupWebDAVURLLength:
		return "s3Endpoint", upTo(maxScheduledBackupWebDAVURLLength), false
	case len(input.S3Region) > maxScheduledBackupS3FieldLength:
		return "s3Region", upTo(maxScheduledBackupS3FieldLength), false
	case len(input.S3Bucket) > maxScheduledBackupS3FieldLength:
		return "s3Bucket", upTo(maxScheduledBackupS3FieldLength), false
	case len(input.S3Prefix) > maxScheduledBackupS3FieldLength:
		return "s3Prefix", upTo(maxScheduledBackupS3FieldLength), false
	case len(input.S3AccessKey) > maxScheduledBackupS3FieldLength:
		return "s3AccessKey", upTo(maxScheduledBackupS3FieldLength), false
	case len(input.S3SecretKey) > maxScheduledBackupPasswordLength:
		return "s3SecretKey", upTo(maxScheduledBackupPasswordLength), false
	case len(input.Password) > maxScheduledBackupPasswordLength:
		return "password", upTo(maxScheduledBackupPasswordLength), false
	case input.S3SecretKey != "" && input.ClearS3Secret:
		return "clearS3Secret", "false with a new s3SecretKey", false
	case input.WebDAVPassword != "" && input.ClearWebDAVPassword:
		return "clearWebdavPassword", "false with a new webdavPassword", false
	case input.Password != "" && input.ClearPassword:
		return "clearPassword", "false with a new password", false
	}
	return "", "", false
}

// refuseScheduledBackupInput answers a schedule its handler found can't be
// saved, naming the field; the handler's own check decides, which the
// operation's description reads (scripts/native-operation-inputs).
func refuseScheduledBackupInput(event *core.RequestEvent, input administratorScheduledBackupInput, wanted storedScheduledBackup) error {
	field, takes, missing := scheduledBackupInputFault(input, wanted)
	switch {
	case field == "":
		return apiError(event, http.StatusBadRequest, errorCodeScheduledBackupInputInvalid, "The backup schedule is not valid.")
	case missing:
		return refuseMissingInput(event, errorCodeScheduledBackupInputInvalid, field, takes)
	}
	apiErrorAbout(event, nil, apiErrorField{Name: field, Problem: takes})
	return apiError(event, http.StatusBadRequest, errorCodeScheduledBackupInputInvalid, "Check "+field+": "+takes)
}

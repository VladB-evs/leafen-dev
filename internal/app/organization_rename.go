package app

import (
	"strings"
	"unicode/utf8"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// An organization is named for its owner when it is made, in its first
// workspace's language (defaultOrganizationName); its owner names it again
// in Settings → Organization, as a workspace's owner renames a workspace,
// or an agent does with the settings change "rename" — the name every
// screen, the app installs' windows and the audit log read. Its audit line
// keeps the name before and after.

// renameOrganization gives the organization the name, 1 to as many
// characters as a workspace's name has.
func renameOrganization(app core.App, organizationID, name string) error {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxWorkspaceCreationNameRunes {
		return organizationSettingsRefused("value is the organization's new name, 1–%d characters", maxWorkspaceCreationNameRunes)
	}
	organization, err := app.FindRecordById(organizationsCollection, organizationID)
	if err != nil {
		return err
	}
	if organization.GetString("name") == name {
		return nil
	}
	organization.Set("name", name)
	return app.Save(organization)
}

// organizationNameNow is the organization's name before a rename, for its
// audit line.
func organizationNameNow(app core.App, organizationID string) (string, error) {
	name := ""
	err := app.DB().NewQuery(`SELECT [[name]] FROM {{leafen_organizations}} WHERE [[id]]={:id}`).
		Bind(dbx.Params{"id": organizationID}).Row(&name)
	return name, err
}

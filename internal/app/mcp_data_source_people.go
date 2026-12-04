package app

import (
	"slices"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// What a data source's fetch says of a workspace's People
// (people_database.go) beyond what it says of any database: what it is and
// who keeps its pages, so an agent doesn't take it for a database someone
// made and try to add people to it, or tell its person of a database they
// never made and find in no sidebar; and its five own properties marked
// `readOnly`, as its rows' writes refuse them (people_database_rules.go) —
// About alone stays open to the workspace's owner, who writes anyone's.
// Notion's API offers its People to no integration, so an agent there never
// meets it.

// mcpFetchPeopleNote follows the read-only note over People's state.
const mcpFetchPeopleNote = "This data source is the workspace's People, which Leafen keeps: one page for each person of the workspace " +
	"(its owner, members, guests and those who have left), added as they join and never by anyone else, so a page can't be added to it " +
	"or removed from it — a person comes in by an invitation to the workspace. Name, Email, Membership Type and Person follow each " +
	"person's account, and About is their profile's, which the workspace's owner may also set. Its owner renames it and adds properties and " +
	"views to it as to any database, and sets the values of the properties added; Leafen names it by its name everywhere. " +
	"A person opens it from search or from someone's profile; no sidebar lists it."

// mcpDataSourceReadOnlyNote is the note over a data source's state: the
// read-only note, and for People what it is, its own properties marked
// read-only in the schema as the reader may not set them.
func mcpDataSourceReadOnlyNote(
	app core.App, authority mcpAuthority, sourceID string, properties []notionMCPDataSourceProperty, schema map[string]any,
) (string, error) {
	people, err := loadPeopleDatabasesOf(app, []string{sourceID})
	if err != nil {
		return "", err
	}
	database, found := people[sourceID]
	if !found {
		return mcpFetchReadOnlyNote, nil
	}
	own := peopleOwnPropertyIDs(database)
	ownerWrites := authority.PrincipalID != "" && authority.PrincipalID == peopleWorkspaceOwner(app, database.WorkspaceID)
	for _, property := range properties {
		if !slices.Contains(own, property.ID) || property.ID == database.AboutPropertyID && ownerWrites {
			continue
		}
		if entry, ok := schema[property.Name].(map[string]any); ok {
			entry["readOnly"] = true
		}
	}
	return mcpFetchReadOnlyNote + "\n" + mcpFetchPeopleNote, nil
}

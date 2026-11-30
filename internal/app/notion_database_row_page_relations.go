package app

import (
	"encoding/json"
	"net/http"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// maxNotionDatabaseRowPageRelations is the most pages one request may name
// in a relation, as Notion's API takes. It limits a write only: a stored
// relation holds any number, as two-way relations, CSV merges and imports
// make them, and every read gives them all (notionRelationRowsShown).
const maxNotionDatabaseRowPageRelations = 100

func notionDatabaseRowPageRelationTarget(
	property storedNotionDatabaseRowPageProperty,
) (string, error) {
	config := struct {
		DataSourceID string `json:"relationDatabaseId"`
	}{}
	if json.Unmarshal([]byte(property.Config), &config) != nil {
		return "", errNotionDatabaseRowPageProjectionInvalid
	}
	target := strings.TrimSpace(config.DataSourceID)
	if target == "" {
		return "", errNotionDatabaseRowPageProjectionInvalid
	}
	return target, nil
}

func projectNotionDatabaseRowPageRelations(
	app core.App,
	authorization notionDatabaseRowPageAuthorization,
	property storedNotionDatabaseRowPageProperty,
	internalIDs []string,
) ([]map[string]any, error) {
	targets, err := notionRelationRowsShown(app, authorization.Identity, property, internalIDs)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]any, 0, len(targets))
	for _, target := range targets {
		// The related page's ID only: naming its database's and data
		// source's too (ensureNotionDatabaseRowPagePublicIdentities) reads
		// them again for every related row of the one database.
		workspaceID := target.Authority.WorkspaceID
		if target.Container.ContainerID != "" {
			workspaceID = target.Container.WorkspaceID
		}
		pageID, err := ensureNotionObjectIdentity(app, notionObjectIdentityRowPage, workspaceID, target.Authority.RowID)
		if err != nil {
			return nil, err
		}
		result = append(result, map[string]any{"id": pageID})
	}
	return result, nil
}

// notionRelationRowsShown are the related rows a reader sees of a relation's
// stored value, in its order, for the relation itself and every rollup over
// it alike: each row once, of any number — Notion's API reads give every
// related page (seen 2026-11-29: 119 listed to their end, and a rollup's
// count and shown values over all of them). A row the reader can't open and
// one in the trash are left out (database_relation_closed_targets.go), as
// Notion's API leaves out a trashed page (seen 2026-11-10); a write keeps
// them. So is a row no longer in the relation's data source, as a move to
// another database leaves one in the relations that held it until they let
// it go: Notion's reads leave a moved page out at once (seen 2026-11-29,
// one-way and two-way relations alike).
func notionRelationRowsShown(
	app core.App, identity notionOAuthBearerIdentity, relation storedNotionDatabaseRowPageProperty, relatedIDs []string,
) ([]notionDatabaseRowPageAuthorization, error) {
	targetSource, err := notionDatabaseRowPageRelationTarget(relation)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(relatedIDs))
	unique := make([]string, 0, len(relatedIDs))
	for _, relatedID := range relatedIDs {
		relatedID = strings.TrimSpace(relatedID)
		if _, duplicate := seen[relatedID]; duplicate || relatedID == "" {
			continue
		}
		seen[relatedID] = struct{}{}
		unique = append(unique, relatedID)
	}
	// What judging each row reads, read for them all at once
	// (database_relation_row_prime.go, page_share_prime.go): judged one by
	// one, a page read of a row a thousand rows relate to took 2.6–4.1 s on a
	// NAS-class server (2026-11-29).
	if err := primeRelationRowsRemembered(app, unique); err != nil {
		return nil, err
	}
	if err := primePageShareRoles(app, identity.PrincipalID, unique); err != nil {
		return nil, err
	}
	shown := make([]notionDatabaseRowPageAuthorization, 0, len(unique))
	for _, relatedID := range unique {
		target, open, err := notionRelationRowOpen(app, identity, nil, relatedID)
		if err != nil {
			return nil, err
		}
		if !open || target.Authority.TrashedAt != 0 || target.Authority.DataSourceID != targetSource {
			continue
		}
		shown = append(shown, target)
	}
	return shown, nil
}

func notionDatabaseRowPageRequestRelations(
	app core.App,
	authorization notionDatabaseRowPageAuthorization,
	property storedNotionDatabaseRowPageProperty,
	raw json.RawMessage,
) ([]string, error) {
	items := []struct {
		ID string `json:"id"`
	}{}
	if json.Unmarshal(raw, &items) != nil || len(items) > maxNotionDatabaseRowPageRelations {
		return nil, notionDatabaseRowPageRequestInvalid(
			"database property %q relation is invalid", property.Name,
		)
	}
	targetSource, err := notionDatabaseRowPageRelationTarget(property)
	if err != nil {
		return nil, err
	}
	result := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		identity, err := resolveNotionObjectIdentity(
			app, notionObjectIdentityRowPage, strings.TrimSpace(item.ID),
		)
		if err != nil || identity.Workspace != authorization.Identity.WorkspaceID {
			return nil, notionRelationPageMissing(item.ID)
		}
		// A page named twice is related once, as Notion relates it.
		if _, duplicate := seen[identity.InternalID]; duplicate {
			continue
		}
		seen[identity.InternalID] = struct{}{}
		// A row the caller can't open — on a page it can't read, or one its
		// views leave out (an unlinked item) — is a page Notion can't find;
		// one in the trash it names.
		target, open, err := notionRelationRowOpen(app, authorization.Identity, nil, identity.InternalID)
		if err != nil {
			return nil, err
		}
		if !open {
			return nil, notionRelationPageMissing(item.ID)
		}
		if target.Authority.DataSourceID != targetSource {
			return nil, notionDatabaseRowPageRequestInvalid(
				"database property %q contains an inaccessible relation", property.Name,
			)
		}
		result = append(result, identity.InternalID)
	}
	return result, nil
}

// notionRelationPageMissing refuses a related page the caller can't open,
// as Notion's API does (seen 2026-11-09: 404 object_not_found, the page
// named and the pages it may be in to share with the integration), naming a
// UUID however it was written in
// its dashed form, as Notion's does (seen 2026-11-10).
func notionRelationPageMissing(id string) error {
	id = strings.TrimSpace(id)
	if dashed, ok := normalizeNotionUUIDRequest(id); ok {
		id = dashed
	}
	return &notionDatabaseRowPageRequestError{
		message:     "There's no page with ID: " + id + " that this integration can reach. If it exists, share the page or database it is in with the integration.",
		missingPage: id,
	}
}

// notionRelationPageNotFound answers a related page the caller can't open
// as Notion's API does, naming the integration.
func notionRelationPageNotFound(event *core.RequestEvent, id string) error {
	return notionNamedObjectNotFound(event, "page", id)
}

// notionNamedObjectNotFound answers a page or block a request names that
// the caller can't reach as Notion's API does, naming it and the integration.
func notionNamedObjectNotFound(event *core.RequestEvent, kind, id string) error {
	name, botID := notionTokenBot(event)
	integration := "the integration"
	if name != "" {
		integration += " \"" + name + "\""
	}
	var data map[string]any
	if botID != "" {
		data = map[string]any{"integration_id": botID}
	}
	return notionCompatibilityErrorWithData(event, http.StatusNotFound, notionErrorObjectNotFound,
		"There's no "+kind+" with ID: "+id+" that this integration can reach. If it exists, share the page or database it is in with "+integration+".", data, nil)
}

package app

import (
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// notionPropertyItemMissing answers a page's property item read naming no
// property its reader sees on the page, as Notion's does: a validation
// error naming the property as the address does, once unescaped (seen twice:
// an id no database has, one in Deleted properties, another database's
// property, and a page outside any database asked for any but its title, all
// "<id> is not a property that exists." at 400). Leafen answered 404 "The
// page has no such property.", which a client of Notion's API reads as a
// page it can't find.
func notionPropertyItemMissing(event *core.RequestEvent, propertyID string) error {
	return notionCompatibilityError(
		event, http.StatusBadRequest, notionErrorValidation,
		propertyID+" is not a property that exists.",
	)
}

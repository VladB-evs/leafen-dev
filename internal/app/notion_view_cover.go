package app

import "encoding/json"

// A board's or a gallery's card preview through the official view API: none,
// the page's cover, a property's picture, or the page's content, which Notion
// keeps two ways (seen 2026-11-30 in two tabs at different times):
// page_content — the first picture in the page's first blocks, else its
// first lines — which its API makes and reads, and page_content_first — the
// page's first block — which a person's "페이지 콘텐츠" sets and its API reads
// but refuses to write. Leafen takes both on write, so what a read gives,
// written back, sets it again.

// notionViewCardPreviews are the official card cover types a native board or
// gallery shows from the page itself rather than from a property.
var notionViewCardPreviews = map[string]string{
	"page_cover": "__page_cover", "page_content": "__page_content_image", "page_content_first": "__page_content",
}

// notionViewCoverTypeForm is a cover's type as Notion's API checks it, its
// refusal naming Notion's three; page_content_first, which its reads give,
// is taken too.
var notionViewCoverTypeForm = notionViewForm{kind: "check", presence: notionViewFormRequired,
	check: func(path string, raw json.RawMessage) string {
		if notionViewRefusedValue(raw) == `"page_content_first"` {
			return ""
		}
		return notionViewFormEnum(notionViewFormRequired, "page_cover", "page_content", "property").refusal(path, raw, true)
	}}

// notionViewCardPreviewDrawn is the preview a board's or gallery's cards
// draw: the view's own, else its type's — a gallery the page's cover, a
// board none (defaultCardPreview in the web app). A gallery made before it
// kept one (an older import, a CSV, a starter) draws its pages' covers.
func notionViewCardPreviewDrawn(viewType string, config map[string]any) string {
	if cover, _ := config["coverProperty"].(string); cover != "" {
		return cover
	}
	if viewType == graphViewTypeGallery {
		return notionViewCardPreviews["page_cover"]
	}
	return "__none"
}

// officialViewCover reads the preview the cards draw; none reads no cover,
// as Notion's API reads one set to none, and so does a property since
// deleted.
func (scope notionViewFilterScope) officialViewCover(viewType string, config map[string]any) (map[string]any, bool) {
	cover := notionViewCardPreviewDrawn(viewType, config)
	if scope.lists(cover) {
		return map[string]any{"type": "property", "property_id": scope.viewID(cover)}, true
	}
	for official, native := range notionViewCardPreviews {
		if cover == native {
			return map[string]any{"type": official}, true
		}
	}
	return nil, false
}

func applyOfficialViewCover(scope notionViewFilterScope, field string, value any, config map[string]any) error {
	switch field {
	case "cover_size":
		if value != "small" && value != "medium" && value != "large" {
			return notionViewFieldCheck(false, field)
		}
		config["cardSize"] = value
	case "cover_aspect":
		if value != "contain" && value != "cover" {
			return notionViewFieldCheck(false, field)
		}
		config["fitImage"] = value == "contain"
	case "cover":
		cover, _ := value.(map[string]any)
		coverType, _ := cover["type"].(string)
		// A property cover naming no property shows the page's content, as
		// Notion's API reads it back (seen 2026-11-12: a board's and a
		// gallery's {type: property}, and one with property_id "").
		if id, _ := cover["property_id"].(string); coverType == "property" && id == "" {
			coverType = "page_content"
		}
		if native, page := notionViewCardPreviews[coverType]; page {
			config["coverProperty"] = native
			return nil
		}
		if coverType != "property" {
			return notionViewFilterInvalid("only page_cover, page_content, page_content_first and property covers are supported")
		}
		id, err := scope.viewPropertyReference(cover["property_id"], nil)
		if err != nil {
			return err
		}
		config["coverProperty"] = id
	}
	return nil
}

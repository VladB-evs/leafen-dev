package app

import "strings"

// A board's or a gallery's card shows, above its properties, a file
// property's picture, or the page's own cover or content, or nothing: the
// view's "카드 미리보기" (Card preview). Notion's view words name only a
// property (COVER "Property"); a gallery of photos kept as page covers then
// couldn't be made through them (2026-11-29). COVER takes the others by the
// words fetch says them in, the official view API's — page_cover,
// page_content (the first picture in the page's first blocks, else its first
// lines), page_content_first (the page's first block, the screen's "페이지
// 콘텐츠"), none — where no property has that name, so what fetch gives,
// written back, sets it again.

// mcpViewCardPreviewShown are the previews that name no property, by the
// word fetch gives each.
var mcpViewCardPreviewShown = map[string]string{
	"page_cover": notionViewCardPreviews["page_cover"], "page_content": notionViewCardPreviews["page_content"],
	"page_content_first": notionViewCardPreviews["page_content_first"], "none": "__none",
}

// cardPreview is the preview COVER names: a property, else a preview that
// names none, written as fetch gives it or in words ("Page cover").
func (change *mcpViewConfigure) cardPreview(name string) (string, error) {
	property, err := change.property(name)
	if err == nil {
		return property.ID, nil
	}
	word := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(name)), " ", "_")
	if preview, known := mcpViewCardPreviewShown[word]; known {
		return preview, nil
	}
	return "", err
}

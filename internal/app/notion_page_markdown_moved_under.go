package app

import (
	"context"
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// pageMarkdownMovedAttempts is how many times a body change that names no
// version its writer read is planned on the page as it is then.
const pageMarkdownMovedAttempts = 5

// replacePageMarkdown writes a change of a page's body, read and planned on
// the body as it is when read (replacePageMarkdownAsRead). One that names no
// version its writer read (BaseVersion, BasePageCursor, BaseGraphRevision) is
// the writer's change to the page as it is: another change saved between its
// read and its write — agents adding to one log page at once — has it read
// and planned again, rather than refused as a page changed since it was read,
// which its writer never read; Notion takes each such append. A change named
// on a version keeps to it. 2026-11-29: three appends sent at once kept one.
func (p *pocketBaseYgoPersistence) replacePageMarkdown(
	ctx context.Context,
	app core.App,
	request pageMarkdownReplacement,
) (pageMarkdownReplaced, error) {
	asWritten := request.BaseVersion == nil && request.BasePageCursor == nil && request.BaseGraphRevision == nil
	for attempt := 1; ; attempt++ {
		result, err := p.replacePageMarkdownAsRead(ctx, app, request)
		if !asWritten || attempt >= pageMarkdownMovedAttempts || !pageMarkdownMovedUnder(err) || ctx.Err() != nil {
			return result, err
		}
	}
}

// pageMarkdownMovedUnder is a write refused because the page or its body
// changed after it was read for the change.
func pageMarkdownMovedUnder(err error) bool {
	requestError := &graphRequestError{}
	return errors.As(err, &requestError) &&
		(requestError.code == errorCodeGraphPageCursorConflict || requestError.code == errorCodeGraphRevisionConflict)
}

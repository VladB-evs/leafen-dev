package app

import (
	"slices"
	"strings"
)

// A site's publish says every field it leaves out or holds wrong in one
// refusal, each named with why: an agent publishing a page learned its
// requestId, then its slug, then its theme, then its header's switches, one
// refusal each (2026-12-03, four refusals for one publish). Its checks are
// validatePublicMutationInput's.

// publicSitePublishRefusal is one refusal of a site's publish for every
// fault found — what every change holds, and the site's own fields — or nil
// for none.
func publicSitePublishRefusal(faults []error) error {
	problems := []apiErrorField{}
	for _, err := range faults {
		if err == nil {
			continue
		}
		if fields := refusalFields(err); len(fields) > 0 {
			problems = append(problems, fields...)
			continue
		}
		problems = append(problems, apiErrorField{Name: publicMutationFieldAction, Problem: refusalReason(err)})
	}
	if len(problems) == 0 {
		return nil
	}
	// One reason said once, though it names several fields (the header's switches).
	reasons := []string{}
	for _, field := range problems {
		if !slices.Contains(reasons, field.Problem) {
			reasons = append(reasons, field.Problem)
		}
	}
	return &requestRefusal{kind: errPublicMutationInvalid, reason: strings.Join(reasons, "; "), fields: problems}
}

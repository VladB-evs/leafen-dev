package app

import "strings"

// Where the plan puts each page and database, and what comes over of what
// it names: the moves it makes and what a skipped page leaves out.

// newNotionMigrationPlanChecker is a checker of plans for a scan, with each
// page and database at its place in Notion.
func newNotionMigrationPlanChecker(summary notionMigrationSummary) *notionMigrationPlanChecker {
	c := &notionMigrationPlanChecker{
		check: notionMigrationPlanCheck{Problems: []notionMigrationIssue{}, Agenda: []notionMigrationIssue{}},
		pages: map[string]notionMigrationPage{}, databases: map[string]notionMigrationDatabase{},
		parents: map[string]string{}, notion: map[string]string{}, moved: map[string]bool{},
		explicit: map[string]bool{}, skipped: map[string]bool{}, included: map[string]bool{},
	}
	for _, page := range summary.Pages {
		key := notionMigrationSourceKey(page.ID)
		c.pages[key] = page
		c.parents[key] = notionMigrationSourceKey(page.ParentID)
		c.notion[key] = c.parents[key]
	}
	for _, database := range summary.Databases {
		key := notionMigrationSourceKey(database.ID)
		c.databases[key] = database
		c.parents[key] = notionMigrationSourceKey(database.ParentID)
		c.notion[key] = c.parents[key]
	}
	return c
}

// reparent moves a page or database under another page of the scan.
func (c *notionMigrationPlanChecker) reparent(key, sourceID, parentSourceID string) {
	if strings.TrimSpace(parentSourceID) == "" {
		return
	}
	parent := notionMigrationSourceKey(parentSourceID)
	if _, ok := c.pages[parent]; !ok || parent == key {
		c.problem(notionMigrationProblemParentInvalid, sourceID, "", parentSourceID)
		return
	}
	c.parents[key], c.moved[key] = parent, true
}

// checkPlaces finds moves that loop and what comes over. A skipped page
// leaves out everything under it in Notion, whatever the plan's entry for
// each says, as the run never reads under it (notion_migration_run_plan.go):
// the plan's as-is entries for the databases there are no reason to refuse
// it (2026-12-01: skipping 260 of a top page's pages refused the plan over
// the 249 databases under them the as-is draft filled in, until each was
// skipped by name). Only a move the plan makes is: a page or database it
// moves out from under a page it leaves out, which the run never reaches,
// or under such a page.
func (c *notionMigrationPlanChecker) checkPlaces() {
	limit := len(c.parents) + 1
	for key := range c.parents {
		at, steps := c.parents[key], 0
		for at != "" && at != key && steps < limit {
			at, steps = c.parents[at], steps+1
		}
		if at == key {
			c.problem(notionMigrationProblemParentInvalid, c.sourceID(key), "", "loop")
			c.parents[key] = ""
		}
	}
	var comes func(key string, depth int) bool
	comes = func(key string, depth int) bool {
		if included, ok := c.included[key]; ok {
			return included
		}
		// Set before its parents are asked, so a loop the check above
		// broke ends here.
		c.included[key] = false
		included := !c.skipped[key]
		for _, parent := range []string{c.notion[key], c.parents[key]} {
			if !included || parent == "" || depth >= limit {
				break
			}
			if _, scanned := c.pages[parent]; scanned && !comes(parent, depth+1) {
				if c.moved[key] {
					c.problem(notionMigrationProblemParentSkipped, c.sourceID(key), "", c.sourceID(parent))
				}
				included = false
			}
		}
		c.included[key] = included
		return included
	}
	for key := range c.parents {
		comes(key, 0)
	}
}

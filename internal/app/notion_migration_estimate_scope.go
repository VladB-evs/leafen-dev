package app

import "math"

// A plan's estimate goes by what the plan brings, not the whole scan: of
// the scan's own requests, the share its pages and databases that come
// hold, and of its blocks those of the pages that come (2026-12-01: a plan
// of 10 pages and 17 rows out of a scan of 449 pages and 1,198 rows was said
// to take one hour to two hours and a quarter, asking 4,836 blocks for their
// comments, and took two and a half minutes). What comes is what the plan's
// check counts (notion_migration_plan_places.go).

// notionMigrationPlanScope is the scan's counts as far as a plan brings
// them: its requests and blocks for the pages and databases that come.
func notionMigrationPlanScope(summary notionMigrationSummary, plan notionMigrationPlan) notionMigrationCounts {
	counts := summary.Counts
	c := newNotionMigrationPlanChecker(summary)
	c.planPlaces(plan)
	c.checkPlaces()
	items, coming, blocks, comingBlocks := 0, 0, 0, 0
	for key, page := range c.pages {
		items, blocks = items+1, blocks+page.Blocks
		if c.included[key] {
			coming, comingBlocks = coming+1, comingBlocks+page.Blocks
		}
	}
	for key := range c.databases {
		items++
		if c.included[key] {
			coming++
		}
	}
	if items > 0 {
		counts.Requests = int(math.Round(float64(counts.Requests) * float64(coming) / float64(items)))
	}
	if blocks > 0 {
		counts.Blocks = int(math.Round(float64(counts.Blocks) * float64(comingBlocks) / float64(blocks)))
	}
	return counts
}

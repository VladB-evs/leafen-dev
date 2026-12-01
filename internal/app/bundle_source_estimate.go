package app

import "math"

// A bundle's move (notion_bundle_sources.go) reads Leafen, not Notion's API:
// the check against the bundle and the report take seconds, not the few
// minutes Notion's check and report take, and its time is said by the minute
// while it is short — a vault of a few notes moves in seconds, and "about 5
// minutes" for it read as something gone wrong. Longer moves round as
// Notion's do (notionMigrationRoundUp).

// bundleMoveRest is a bundle's check, report and the rest, in minutes: the
// least and the most, as notionMigrationEstimateOf reckons Notion's.
var bundleMoveRest = [2]float64{0.1, 0.5}

// bundleMoveShortMinutes is how long a bundle's time stays said by the minute.
const bundleMoveShortMinutes = 5

// bundleMoveRoundUp rounds a bundle's time up: to the minute while short.
func bundleMoveRoundUp(minutes float64) int {
	if minutes <= bundleMoveShortMinutes {
		return max(1, int(math.Ceil(minutes)))
	}
	return notionMigrationRoundUp(minutes)
}

// bundleMoveRoundDown rounds a bundle's time down: to the minute while short.
func bundleMoveRoundDown(minutes float64) int {
	if minutes <= bundleMoveShortMinutes {
		return max(1, int(math.Floor(minutes)))
	}
	return notionMigrationRoundDown(minutes)
}

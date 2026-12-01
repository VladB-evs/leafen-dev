package app

// A database deleted for good from the trash is out of everyone's sight for
// its 30 days (database_deletion_hold.go), and what finds the database a
// mention names reads it as not found then, as one purged reads: the app's
// preview of it (readDatabaseMentionPreview, readDataSourceMentionPreview),
// the page its mentions stand by (mcpDatabaseHolderPageIDRead), which reads
// them "찾을 수 없음" on screen, to agents and in search alike, the database
// the public API and its Markdown find by its own ID
// (loadNotionMentionedDatabase), and a source of it by its address
// (dataSourceDatabase). Each found it by its container, or the trash's
// record of its block, alone, and read it as in the trash: its mentions kept
// its name, its preview who sent it there and when, and an agent's Markdown
// named it, for the 30 days.

// databaseHeldSQL says the database the expression names by its block's ID
// is in its 30 days: one whose block left its page, or a source database
// whose block is in the trash of deleted blocks, held by its own ID or by
// the trashed block it went there with.
func databaseHeldSQL(id string) string {
	return `(` + deletionHeldSQL(id) + ` OR EXISTS (
		SELECT 1 FROM {{leafen_database_container_trash}} AS [[held_block]]
		WHERE [[held_block]].[[container_id]] = ` + id + `
			AND ` + deletionHeldSQL("[[held_block]].[[root_block_id]]") + `))`
}

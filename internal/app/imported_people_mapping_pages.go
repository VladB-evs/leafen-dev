package app

// The imported people mapping lists the people one set of pages names and
// maps them on the same set: the scan (imported_people_mapping_scan.go) and a
// mapping's discovery (imported_people_mapping_storage.go) ask which pages by
// importedPeopleMappingPagesSQL, so a person mapped leaves the list. A
// database row's page is one of them: its body names people as any page's
// does, and a database on it holds values and views of its own (2026-12-02:
// the scan listed the people row pages' bodies mention, and the mapping
// passed those pages over, so a mapped person stayed listed).

// importedPeopleMappingPagesSQL is, in a query, whether the page record the
// alias names is one of the workspace's ({:workspaceId}, its pages' owner
// {:owner}) that its move has finished bringing.
func importedPeopleMappingPagesSQL(alias string) string {
	return alias + ".[[workspace]]={:workspaceId} AND " + alias + ".[[owner]]={:owner} AND " +
		alias + ".[[notion_import_staging]]=FALSE"
}

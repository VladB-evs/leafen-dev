package app

// Which way in suits whom, said beside the way that asks the most of the
// person coming in (2026-11-29: an administrator's agent made a server
// account for an outside partner, whose first link asked for a password
// before anything else, while the same server's invitations let people in by
// a name alone): an account an administrator makes is for someone of the
// team, who chooses their own password at its first link and logs in with
// their email and it from then on (administrator_account_links.go); a guest
// or an outside partner comes in by a name alone through a guest invite link
// (page_guest_links.go) or a page shared by their email, and a workspace's
// new member through its invitation by name or by email. The operations list
// gives the note beside POST /admin/accounts, after the note on its link's
// fields (agent_secret_notes.go); the server's users screen says the same
// above its form (AdministratorAccountCreate.tsx), and a row's share refused
// for someone outside offers the name-only ways first
// (database_row_page_share_next.go).

// administratorAccountWayNote is the note.
const administratorAccountWayNote = "An account made here is for someone of the team who logs in to this server: " +
	"its first link has them choose their own password before anything else, and they log in with their email and it from then on. " +
	"A guest or an outside partner who needs some pages comes in by a name alone, with no password: a guest invite link to those pages " +
	"(POST /workspaces/{workspaceId}/page-guest-links), or the pages shared by their email (POST /pages/{pageId}/public-mutations, " +
	"action grant_permission, principalType email); a new member of a workspace, by its invitation by name " +
	"(POST /workspaces/{workspaceId}/name-invitations) or by email (POST /workspaces/{workspaceId}/members)."

func init() {
	shape := nativeOperationShape("POST /admin/accounts")
	note := administratorAccountWayNote
	if held := nativeOperationNotes[shape]; held != "" {
		note = held + " " + note
	}
	nativeOperationNotes[shape] = note
}

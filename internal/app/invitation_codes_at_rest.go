package app

import (
	"crypto/sha256"
	"encoding/base64"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// An invitation's code lets whoever holds it in: an invitation by name's
// (workspace_name_invitations.go), an email invitation's sign-up token
// (signup_invitations.go), and a workspace's or teamspace's invite link's
// key (workspace_invite_links.go, teamspace_invite_links.go). The database
// never keeps the code itself, as it keeps a guest invite link's
// (page_guest_links.go): an invitation is found by its code's hash, so
// whoever reads the database alone holds no code that works. Where a screen
// copies the link again (a waiting invitation by name, an invite link that
// is on, an email invitation where the server sends no mail) the code is
// kept sealed too, under the key the server seals its other stored secrets
// with (administrator_settings_crypto.go), as a public share link's is: the
// key lives beside the database, not in it, and goes with it only in a
// backup, which backup protection seals whole. An invitation that can no
// longer be used keeps no seal. Every kind keeps its code this way, here.

// invitationCodeHashRunes is how long a code's hash is: SHA-256 in
// unpadded base64url.
const invitationCodeHashRunes = 43

// invitationCodeHash is the hash an invitation is found by. A code is long
// and random, so a plain hash is enough: it can't be guessed back.
func invitationCodeHash(code string) string {
	sum := sha256.Sum256([]byte(code))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// sealInvitationCode seals a code for the screen to copy its link again.
func sealInvitationCode(app core.App, code string) (string, error) {
	return encryptAdministratorSetting(app, cipherInvitationCode, code)
}

// sealInvitationCodes seals several codes under one read of the key.
func sealInvitationCodes(app core.App, codes []string) ([]string, error) {
	return encryptAdministratorSettings(app, cipherInvitationCode, codes)
}

// openInvitationCode is the code a seal keeps; "" for none.
func openInvitationCode(app core.App, sealed string) (string, error) {
	return decryptAdministratorSetting(app, sealed)
}

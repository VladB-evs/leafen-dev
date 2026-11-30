package app

import "strings"

// What a token's switch ("모두 맡기기") asks about, as its person reads it in
// every ask, in the switch's own question (mcp_token_hand_over.go) and on
// its screen (the token page's description, which says the same list): each
// route the switch asks about is one of these kinds, by its kind of action
// (mcpActionFamily) or as named in mcpAskedKindOf. The server names, as it
// starts, a route the switch asks about that is none of them, and a kind no
// route is (checkAskedActionNames): the list named neither a workspace's
// search rebuilt, a group deleted nor the server exported, which it asked
// about (2026-11-29).
var mcpAskedKinds = []struct {
	kind  string
	words mcpWords
}{
	{"delete", mcpWords{"영구 삭제", "deleting for good"}},
	{"sharing", mcpWords{"공유·공개·권한 바꾸기", "changing sharing, publishing or permissions"}},
	{"members", mcpWords{"멤버·게스트·그룹 바꾸기", "changing members, guests or groups"}},
	{"account", mcpWords{"계정의 관리자 지정·사용 중지·로그아웃·비밀번호 초기화·2단계 인증 끄기·삭제",
		"making an account an administrator or disabling, logging out, resetting the password of, turning off the 2-step verification of or deleting it"}},
	{"ownSignIn", mcpWords{"내 비밀번호·앱 비밀번호 없애기", "removing your password or an app password"}},
	{"disconnect", mcpWords{"에이전트·앱·외부 서비스 연결 끊기", "disconnecting an agent, an app or an external service"}},
	{"appSecrets", mcpWords{"앱의 비밀값·계정 정보·게스트 링크·훅 연결 없애기",
		"removing an app’s secrets, the credentials people gave it, its guest links or its hooks’ organizations"}},
	{"tokens", mcpWords{"토큰 철회, 토큰·훅 비밀 다시 만들기", "revoking a token, making a token or a hook’s secret again"}},
	{"webhook", mcpWords{"웹훅 삭제", "deleting a webhook"}},
	{"search", mcpWords{"검색 색인 다시 만들기", "rebuilding a workspace’s search index"}},
	{"backups", mcpWords{"백업 복원·보호 수단 없애기", "restoring backups or taking a way they’re protected away"}},
	{"standby", mcpWords{"대기 서버 합류·전환", "joining or taking over as a standby server"}},
	{"export", mcpWords{"서버 전체 내보내기", "exporting the whole server"}},
	{"move", mcpWords{"워크스페이스·서버 옮기기", "moving a workspace or the server"}},
	{"organization", mcpWords{"조직 관리", "managing the organization"}},
}

// mcpAskedKindOf are the routes the switch asks about whose kind isn't their
// kind of action's: the server's administration (all one kind of action),
// and what is none.
var mcpAskedKindOf = map[string]string{
	"PUT /admin/accounts/{accountId}/administrator":                                             "account",
	"PATCH /admin/accounts/{accountId}/state":                                                   "account",
	"POST /admin/accounts/{accountId}/sessions/revoke":                                          "account",
	"POST /admin/accounts/{accountId}/sessions/{sessionId}/revoke":                              "account",
	"PUT /admin/accounts/{accountId}/password":                                                  "account",
	"DELETE /admin/accounts/{accountId}/two-step":                                               "account",
	"POST /admin/accounts/{accountId}/cleanup":                                                  "account",
	"POST /admin/accounts/{accountId}/cleanup/{jobId}/commit":                                   "account",
	"DELETE /account/password":                                                                  "ownSignIn",
	"DELETE /account/app-passwords/{passwordId}":                                                "ownSignIn",
	"DELETE /mcp/connections/{id}":                                                              "disconnect",
	"DELETE /mcp-services/{serviceId}":                                                          "disconnect",
	"DELETE /apps/{appId}":                                                                      "disconnect",
	"DELETE /workspaces/{workspaceId}/apps/{appId}":                                             "disconnect",
	"POST /workspaces/{workspaceId}/connections/{grantId}/disconnect":                           "disconnect",
	"DELETE /workspaces/{workspaceId}/internal-connections/{connectionId}":                      "disconnect",
	"DELETE /admin/apps/installs/{installId}/credentials":                                       "appSecrets",
	"DELETE /admin/apps/installs/{installId}/secrets/{name}":                                    "appSecrets",
	"POST /admin/apps/installs/{installId}/guests/links/{linkId}/revoke":                        "appSecrets",
	"DELETE /admin/apps/installs/{installId}/hooks/{hook}/orgs/{organizationId}":                "appSecrets",
	"POST /workspaces/{workspaceId}/personal-access-tokens/{tokenId}/revoke":                    "tokens",
	"POST /mcp/connections/{id}/token":                                                          "tokens",
	"POST /workspaces/{workspaceId}/internal-connections/{connectionId}/token":                  "tokens",
	"POST /admin/apps/installs/{installId}/hooks/{hook}/secret":                                 "tokens",
	"DELETE /workspaces/{workspaceId}/webhooks/{webhookId}":                                     "webhook",
	"DELETE /workspaces/{workspaceId}/internal-connections/{connectionId}/webhooks/{webhookId}": "webhook",
	"POST /workspaces/{workspaceId}/search/rebuild":                                             "search",
	"POST /admin/backups/replica/restore":                                                       "backups",
	"POST /admin/backups/schedule/restore":                                                      "backups",
	"DELETE /admin/backups/schedule/restore":                                                    "backups",
	"POST /admin/backups/schedule/restore/undo":                                                 "backups",
	"DELETE /admin/backups/protection/{way}":                                                    "backups",
	"PUT /admin/backups/standby/join":                                                           "standby",
	"POST /admin/backups/standby/takeover":                                                      "standby",
	"POST /admin/product-exports":                                                               "export",
	"POST /admin/server-move/in":                                                                "move",
	"POST /admin/server-move/out":                                                               "move",
	"POST /workspaces/{workspaceId}/move-out":                                                   "move",
	"POST /pages/{pageId}/leave":                                                                "sharing",
	"POST /admin/workspaces/{workspaceId}/pages/{pageId}/take-over":                             "sharing",
	"POST /admin/workspaces/{workspaceId}/public/{kind}/{itemId}/disable":                       "sharing",
	"DELETE /workspaces/{workspaceId}/groups/{groupId}":                                         "members",
}

// mcpAskedKind is the kind of a route the switch asks about, or "".
func mcpAskedKind(operation string) string {
	if kind, named := mcpAskedKindOf[operation]; named {
		return kind
	}
	switch family := mcpActionFamily(operation); family {
	case "delete", "sharing", "members", "organization":
		return family
	}
	return ""
}

// mcpAskedActions says the kinds in the language, as one list.
func mcpAskedActions(language int) string {
	said := make([]string, 0, len(mcpAskedKinds))
	for _, kind := range mcpAskedKinds {
		said = append(said, kind.words[language])
	}
	if language == 1 {
		return strings.Join(said[:len(said)-1], ", ") + ", and " + said[len(said)-1]
	}
	return strings.Join(said, ", ")
}

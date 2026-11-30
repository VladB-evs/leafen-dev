package app

import "strings"

// An agent's entry for this Leafen may hold an address the server no longer
// answers at: a temporary link changes each time the server starts, and the
// old one reaches nothing (a Cloudflare 530). The entry is still this
// server's — its name, leafen-<server>-<code>, carries the server's code,
// which no address change touches (agent_entry_names.go), and its key still
// works at the new address. So a connection text's script checks an entry by
// that name too, at whatever address it holds, with its own key at the
// address the text was given at (never the entry's own, which may be gone).
// One that works as the person connecting is the same connection: its
// address alone is written anew, its key as it was, and nothing is traded or
// made. Answered at once, the script looked for entries at this Leafen's
// addresses only, went in beside the old one with a new key each time the
// server started, and once every name was taken stopped with "nothing was
// traded" and an earlier entry to disconnect at its dead address
// (2026-11-29). An entry found by its name alone that Leafen refuses the key
// of may be another server's of the same name: it is left out of those
// Leafen names as refused.

// hereOrigin is the origin the entries are checked at, "" for each entry's own.
func (reach agentEntryReach) hereOrigin() string {
	return strings.TrimSuffix(reach.Here, nativeMCPPath)
}

// agentEntryReachAt is reach with this server's entry names, checked at
// origin, the address the connection text was given at.
func agentEntryReachAt(reach agentEntryReach, names []string, origin string) agentEntryReach {
	reach.Names = names
	if origin = strings.TrimRight(origin, "/"); origin != "" {
		reach.Here = origin + nativeMCPPath
	}
	return reach
}

// shAgentEntryOurs is the shell that sets O for the entry "$M" at "$A": 1 at
// an address of this Leafen, 2 by its name alone, "" for neither.
func shAgentEntryOurs(reach agentEntryReach) string {
	addresses := []string{}
	for _, address := range reach.Addresses {
		addresses = append(addresses, shellQuoted(address))
	}
	line := `O=""; case "$A" in ` + strings.Join(addresses, "|") + `) O=1;; esac; `
	if len(reach.Names) > 0 {
		names := []string{}
		for _, name := range reach.Names {
			names = append(names, shellQuoted(name))
		}
		line += `case "$M" in ` + strings.Join(names, "|") + `) [ -n "$O" ] || O=2;; esac; `
	}
	return line
}

// agentEntryMovedWords says an entry's address was written anew.
func agentEntryMovedWords(client, here string) string {
	return client + "'s $W held an earlier address of this Leafen ($WA), which no longer reaches it: it now holds " + here +
		", with its key as it was, the same connection"
}

// claudeCodeMoveLine writes the address of a working entry found by its name
// alone ($WA, its header in $WK) anew in Claude Code: removed and added again
// at once under its name with its own header, put back as it was if adding
// fails (W then emptied, so the script goes on as if none worked).
func claudeCodeMoveLine(reach agentEntryReach) string {
	if reach.Here == "" || len(reach.Names) == 0 {
		return ""
	}
	entry := func(address string) string {
		return `"{\"type\":\"http\",\"url\":\"` + address + `\",\"headers\":{\"Authorization\":\"${WK#Authorization: }\"}}"`
	}
	return `if [ -n "$WA" ]; then if "$C" mcp remove "$W" --scope "$S" >/dev/null 2>&1 && ` +
		`"$C" mcp add-json --scope "$S" "$W" ` + entry(reach.Here) + ` >/dev/null 2>&1; then A=` + shellQuoted(reach.Here) + `; ` +
		`printf '%s\n' "` + agentEntryMovedWords("Claude Code", reach.Here) + `"; ` +
		`else "$C" mcp add-json --scope "$S" "$W" ` + entry("$WA") + ` >/dev/null 2>&1; W=""; fi; fi; `
}

// codexMoveLine is the same for Codex: the url line of its table in
// config.toml ($F) written anew, the file replaced whole.
func codexMoveLine(reach agentEntryReach) string {
	if reach.Here == "" || len(reach.Names) == 0 {
		return ""
	}
	return `if [ -n "$WA" ]; then if awk -v h="[mcp_servers.$W]" -v u=` + shellQuoted(reach.Here) + ` ` +
		`'index($0, "[") == 1 { f = $0 == h } f && $0 ~ /^ *url *= *"/ { $0 = "url = \"" u "\"" } { print }' "$F" > "$F.leafen-new" && ` +
		`mv "$F.leafen-new" "$F"; then A=` + shellQuoted(reach.Here) + `; printf '%s\n' "` + agentEntryMovedWords("Codex", reach.Here) + `"; ` +
		`else rm -f "$F.leafen-new"; W=""; fi; fi; `
}

// psAgentEntryOurs is shAgentEntryOurs in PowerShell, for $M at $A, with $P
// this Leafen's addresses.
func psAgentEntryOurs(reach agentEntryReach) string {
	names := []string{}
	for _, name := range reach.Names {
		names = append(names, psQuoted(name))
	}
	return "$O = 0; if ($P -contains $A) { $O = 1 } elseif (@(" + strings.Join(names, ", ") + ") -contains $M) { $O = 2 }; "
}

// psClaudeCodeMoveLine is claudeCodeMoveLine in PowerShell ($WK the header's value).
func psClaudeCodeMoveLine(reach agentEntryReach) string {
	if reach.Here == "" || len(reach.Names) == 0 {
		return ""
	}
	add := func(address string) string {
		return "& $C mcp add --transport http --scope $S $W " + address + ` --header "Authorization: $WK" *> $null; `
	}
	return "if ($WA) { & $C mcp remove $W --scope $S *> $null; " + add(psQuoted(reach.Here)) +
		"if ($LASTEXITCODE -eq 0) { $A = " + psQuoted(reach.Here) + "; " + `"` + agentEntryMovedWords("Claude Code", reach.Here) + `" } ` +
		"else { " + add("$WA") + "$W = '' } }; "
}

// psCodexMoveLine is codexMoveLine in PowerShell, over config.toml's lines ($Q, file $F).
func psCodexMoveLine(reach agentEntryReach) string {
	if reach.Here == "" || len(reach.Names) == 0 {
		return ""
	}
	return "if ($WA) { try { $I = $false; $Q = @($Q | ForEach-Object { if ($_.StartsWith('[')) { $I = ($_ -eq \"[mcp_servers.$W]\") }; " +
		`if ($I -and $_ -match '^\s*url\s*=\s*"') { 'url = "' + ` + psQuoted(reach.Here) + ` + '"' } else { $_ } }); ` +
		"[IO.File]::WriteAllLines($F, $Q); $A = " + psQuoted(reach.Here) + "; " + `"` + agentEntryMovedWords("Codex", reach.Here) + `" } catch { $W = '' } }; `
}

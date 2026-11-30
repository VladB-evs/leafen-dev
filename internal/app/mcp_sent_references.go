package app

import "strings"

// mcpSentReferences keeps how an agent wrote each page or person a write
// names, by the Public API ID the planner reads it by, so what stops the
// write names it as the agent wrote it, as Notion's MCP does (seen
// 2026-11-10: "not-a-page", mcpInvalidReference).
type mcpSentReferences map[string]string

// note keeps how the agent wrote what the planner reads as id.
func (sent mcpSentReferences) note(id, written string) {
	if sent != nil {
		sent[id] = strings.TrimSpace(written)
	}
}

// as is id as the agent wrote it.
func (sent mcpSentReferences) as(id string) string {
	if written, ok := sent[id]; ok && written != "" {
		return written
	}
	return id
}

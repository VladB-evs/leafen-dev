package smoke

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

// committedTools keeps the tool lists TestMCPContract holds the endpoints
// to; LEAFEN_SMOKE_REWRITE=1 writes it again from a new server's lists.
const committedTools = "testdata/contract/mcp-tools.json"

// committedTool is a tool as testdata/contract/mcp-tools.json keeps it.
type committedTool struct {
	Name     string   `json:"name"`
	Required []string `json:"required"`
}

// The native endpoint and the Notion-compatible one each list the tools
// committed for them, an agent connection's lists on a new server.
func (m *mcpContract) toolsAsCommitted(t *testing.T) {
	if version := m.session.InitializeResult().ProtocolVersion; version != mcpProtocolNow {
		t.Fatalf("the native endpoint connected under the protocol %q, not %s", version, mcpProtocolNow)
	}
	native := listTools(t, m.session)
	strict := listTools(t, connectMCPAs(t, m.c.origin+"/mcp", m.c.key, ""))
	m.tools = map[string]listedTool{}
	for _, tool := range native {
		m.tools[tool.Name] = tool
		m.native = append(m.native, tool.Name)
	}
	current := map[string][]committedTool{mcpPath: committed(native), "/mcp": committed(strict)}
	if os.Getenv("LEAFEN_SMOKE_REWRITE") == "1" {
		if err := os.WriteFile(committedTools, encodeCommittedTools(current), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s: %d native tools, %d Notion-compatible", committedTools, len(native), len(strict))
		return
	}
	raw, err := os.ReadFile(committedTools)
	if err != nil {
		t.Fatal(err)
	}
	var kept map[string][]committedTool
	if err := json.Unmarshal(raw, &kept); err != nil {
		t.Fatalf("%s: %v", committedTools, err)
	}
	changes := []string{}
	for _, endpoint := range []string{mcpPath, "/mcp"} {
		changes = append(changes, toolChanges(endpoint, kept[endpoint], current[endpoint])...)
	}
	if len(changes) > 0 {
		t.Fatalf("the MCP tool lists changed from %s:\n%s\nIf that is meant, write the list again in the same commit: "+
			"LEAFEN_SMOKE_REWRITE=1 go test -run TestMCPContract ./internal/smoke", committedTools, strings.Join(changes, "\n"))
	}
}

// committed is a list as the file keeps it, by name.
func committed(tools []listedTool) []committedTool {
	kept := []committedTool{}
	for _, tool := range tools {
		required := slices.Clone(tool.Required)
		slices.Sort(required)
		kept = append(kept, committedTool{Name: tool.Name, Required: required})
	}
	slices.SortFunc(kept, func(a, b committedTool) int { return strings.Compare(a.Name, b.Name) })
	return kept
}

// encodeCommittedTools writes the lists one tool to a line, so a change is
// one line of the diff.
func encodeCommittedTools(lists map[string][]committedTool) []byte {
	var out bytes.Buffer
	out.WriteString("{\n")
	endpoints := []string{mcpPath, "/mcp"}
	for index, endpoint := range endpoints {
		name, _ := json.Marshal(endpoint)
		fmt.Fprintf(&out, "  %s: [\n", name)
		for at, tool := range lists[endpoint] {
			line, _ := json.Marshal(tool)
			out.WriteString("    ")
			out.Write(line)
			if at < len(lists[endpoint])-1 {
				out.WriteString(",")
			}
			out.WriteString("\n")
		}
		out.WriteString("  ]")
		if index < len(endpoints)-1 {
			out.WriteString(",")
		}
		out.WriteString("\n")
	}
	out.WriteString("}\n")
	return out.Bytes()
}

// toolChanges says how one endpoint's list differs from the one kept.
func toolChanges(endpoint string, kept, current []committedTool) []string {
	changes := []string{}
	before := map[string][]string{}
	for _, tool := range kept {
		before[tool.Name] = tool.Required
	}
	for _, tool := range current {
		required, was := before[tool.Name]
		switch {
		case !was:
			changes = append(changes, fmt.Sprintf("  %s lists %s, which isn't kept", endpoint, tool.Name))
		case !slices.Equal(required, tool.Required):
			changes = append(changes, fmt.Sprintf("  %s's %s requires %q, not %q", endpoint, tool.Name, tool.Required, required))
		}
		delete(before, tool.Name)
	}
	for name := range before {
		changes = append(changes, fmt.Sprintf("  %s no longer lists %s", endpoint, name))
	}
	slices.Sort(changes)
	return changes
}

// An agent connecting under the older protocol, by initialize, is given the
// same tools.
func (m *mcpContract) olderProtocolListsTheSame(t *testing.T) {
	older := connectMCPAs(t, m.c.mcpURL, m.c.key, mcpProtocolOlder)
	if version := older.InitializeResult().ProtocolVersion; version != mcpProtocolOlder {
		t.Fatalf("asked for %s, the native endpoint connected under %q", mcpProtocolOlder, version)
	}
	names := []string{}
	for _, tool := range listTools(t, older) {
		names = append(names, tool.Name)
	}
	if !slices.Equal(names, m.native) {
		t.Fatalf("under %s the native endpoint lists %d tools, under %s %d", mcpProtocolOlder, len(names), mcpProtocolNow, len(m.native))
	}
}

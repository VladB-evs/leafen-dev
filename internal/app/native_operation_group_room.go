package app

import (
	"fmt"
	"slices"
	"strings"
)

// Each group of leafen_operations' map is short enough for an agent to read
// at once: thirty operations and tools at most. Which group each one is in
// is written by hand in the data (native_operation_groups.json), so an
// operation put into a full group made it longer with no one seeing (two
// groups once held 33, found only when a check of the answers ran). The
// server checks the data as it makes its first MCP server, beside the map's
// own budget (native_operation_map_room.go), and doesn't start when a group
// holds more, or when an operation or tool is put in a group the data
// doesn't name, which the map would show as one more group no line
// describes and this count would miss.
// An installed app's own tools join the apps group where a connection lists
// them, past what the data holds (mcpToolGroupEntryOf).

// nativeOperationGroupMost is how many operations and tools a group holds at
// most.
const nativeOperationGroupMost = 30

// nativeOperationGroupsHeld is how many operations and tools the data puts
// in each group.
func nativeOperationGroupsHeld(data nativeOperationGroupsData) map[string]int {
	held := map[string]int{}
	for _, entry := range data.Operations {
		held[entry.Group]++
	}
	for _, entry := range data.Tools {
		held[entry.Group]++
	}
	return held
}

// checkNativeOperationGroupRoom says which groups hold more than they may,
// and which operations and tools are in a group the data doesn't name.
func checkNativeOperationGroupRoom() error {
	data, err := nativeOperationGroupsParsed()
	if err != nil {
		return err
	}
	held := nativeOperationGroupsHeld(data)
	named := map[string]bool{}
	full := []string{}
	for _, group := range data.Groups {
		named[group.Name] = true
		if held[group.Name] > nativeOperationGroupMost {
			full = append(full, fmt.Sprintf("%s holds %d", group.Name, held[group.Name]))
		}
	}
	unnamed := []string{}
	for id, entry := range data.Operations {
		if !named[entry.Group] {
			unnamed = append(unnamed, fmt.Sprintf("%s in %q", id, entry.Group))
		}
	}
	for name, entry := range data.Tools {
		if !named[entry.Group] {
			unnamed = append(unnamed, fmt.Sprintf("%s in %q", name, entry.Group))
		}
	}
	slices.Sort(unnamed)
	problems := []string{}
	if len(full) > 0 {
		problems = append(problems, fmt.Sprintf("groups past %d operations and tools — move some to a group they fit, "+
			"or split one in two, each named for what a person sets out to do: %s", nativeOperationGroupMost, strings.Join(full, ", ")))
	}
	if len(unnamed) > 0 {
		problems = append(problems, "in a group the data doesn't name: "+strings.Join(unnamed, ", "))
	}
	if len(problems) > 0 {
		return fmt.Errorf("leafen_operations' groups (native_operation_groups.json): %s", strings.Join(problems, "; "))
	}
	return nil
}

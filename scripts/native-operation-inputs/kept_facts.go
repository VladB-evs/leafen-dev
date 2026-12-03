package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
)

// What the list said a field takes stays said unless the source stopped
// saying it on purpose. The list is read from how checks are written, and a
// check written in a shape it doesn't read — moved where the readers don't
// follow, or worded another way — would leave the field saying less, and
// leafen_operations, and every refusal naming its fields, with it, while the
// server refuses the same requests (2026-12-03: a site publish's requestId,
// its themes, a teamspace member's principal types and a join request's
// answers left the list without a word). So writing a list where a field
// the one before also has is no longer needed, no longer closed, or no
// longer takes a value or key it took fails, naming each, unless --drop
// names that field: what the server truly stopped asking is dropped by
// name, and a check the list stopped reading is written where it reads it.
//
//	go run ./scripts/native-operation-inputs --drop=PublicMutationInput.requestId,postPages?limit

// dropFlag names the fields whose facts may go: a record's as
// record.field, a query's as operation?name.
const dropFlag = "--drop="

// keepFacts fails where inputs say less of a field than the list written
// at path does; a list it can't read (none yet, or a merge's conflict in
// it) holds nothing to keep, and --check compares the whole list instead.
func keepFacts(path string, inputs map[string]input) error {
	written, err := os.ReadFile(path)
	if err != nil || slices.Contains(os.Args[1:], "--check") {
		return nil
	}
	before := map[string]input{}
	if json.Unmarshal(written, &before) != nil {
		fmt.Fprintf(os.Stderr, "%s isn't a list this writes, so nothing it said was kept: to keep it, check out either side's list and run again\n", path)
		return nil
	}
	dropped := map[string]bool{}
	for _, argument := range os.Args[1:] {
		if names, isDrop := strings.CutPrefix(argument, dropFlag); isDrop {
			for _, name := range strings.Split(names, ",") {
				dropped[strings.TrimSpace(name)] = true
			}
		}
	}
	lost := map[string][]string{}
	operations := map[string][]string{}
	compare := func(operation, name string, was []field, now []field) {
		for _, old := range was {
			key := name + old.Name
			index := slices.IndexFunc(now, func(entry field) bool { return entry.Name == old.Name })
			if index < 0 || dropped[key] {
				continue
			}
			said := factsLost(old, now[index])
			if len(said) == 0 {
				continue
			}
			if !slices.Contains(operations[key], operation) {
				operations[key] = append(operations[key], operation)
			}
			for _, fact := range said {
				if !slices.Contains(lost[key], fact) {
					lost[key] = append(lost[key], fact)
				}
			}
		}
	}
	for operation, old := range before {
		now, still := inputs[operation]
		if !still {
			continue
		}
		for record, fields := range old.Records {
			compare(operation, record+".", fields, now.Records[record])
		}
		compare(operation, operation+"?", old.Query, now.Query)
	}
	if len(lost) == 0 {
		return nil
	}
	keys := make([]string, 0, len(lost))
	for key := range lost {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		sort.Strings(operations[key])
		lines = append(lines, fmt.Sprintf("  %s %s (%s)", key, strings.Join(lost[key], "; "), strings.Join(operations[key], ", ")))
	}
	return fmt.Errorf("this would say less than %s does:\n%s\n"+
		"A check saying so sits where this reads none: write it in the validator, or in a function the validator hands the body to, "+
		"as the checks it reads are written. If the server no longer asks it, run again with %s%s",
		path, strings.Join(lines, "\n"), dropFlag, strings.Join(keys, ","))
}

// factsLost are what a field said before that it no longer says.
func factsLost(was, now field) []string {
	lost := []string{}
	if was.Required && !now.Required {
		lost = append(lost, "is no longer needed")
	}
	if was.Closed && !now.Closed {
		lost = append(lost, "no longer takes only its values")
	}
	gone := func(what string, before, after []string) {
		missing := []string{}
		for _, value := range before {
			if !slices.Contains(after, value) {
				missing = append(missing, value)
			}
		}
		if len(missing) > 0 {
			lost = append(lost, fmt.Sprintf("no longer %s %s", what, strings.Join(missing, ", ")))
		}
	}
	gone("takes the values", was.Values, now.Values)
	gone("takes the keys", was.Keys, now.Keys)
	gone("needs the keys", was.RequiredKeys, now.RequiredKeys)
	return lost
}

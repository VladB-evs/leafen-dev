package app

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// nativeOperationListedRule says whether leafen_operations lists a route, by
// its key rule: a route closed with its reason is listed with it, so a key
// learns what it can't do and why; SCIM's protocol and what needs no sign-in
// aren't.
func nativeOperationListedRule(rule userKeyRule) bool {
	return !(rule.scope == userKeyScopeClosed && rule.reason == "") && rule.place != userKeyPlacePublic
}

// checkNativeOperationGroupRoutes names, as the server starts
// (checkRouteClasses), each route leafen_operations lists that the groups'
// data (native_operation_groups.json) puts in no group: the map shows it
// only under "other", a group no line describes, with no summary or other
// names to find it by (2026-12-02: the route that makes a member an owner and
// GET /data-epoch sat there until a check of the answers ran). A development
// build stops there, so a route gets its group before it is merged; a
// release build starts, listing it under other as before.
func checkNativeOperationGroupRoutes(app core.App, routes []nativeRoute) error {
	data, err := nativeOperationGroupsParsed()
	if err != nil {
		return err
	}
	ungrouped := []string{}
	for _, route := range routes {
		if rule, _ := userKeyRuleOfRoute(route.Method, route.Path); !nativeOperationListedRule(rule) {
			continue
		}
		id := route.Method + " " + route.Path
		if entry, kept := data.Operations[nativeOperationShape(id)]; !kept || entry.Group == "" {
			ungrouped = append(ungrouped, id)
		}
	}
	if len(ungrouped) == 0 {
		return nil
	}
	problem := fmt.Sprintf("%d operations are in no group of native_operation_groups.json: give each its group, "+
		"a one-line summary and the other names it goes by: %s", len(ungrouped), strings.Join(ungrouped, ", "))
	if unclassifiedRoutesStopStart {
		return errors.New(problem)
	}
	log.Printf("leafen: %s", problem)
	app.Logger().Warn("leafen operations in no group", "count", len(ungrouped), "operations", ungrouped)
	return nil
}

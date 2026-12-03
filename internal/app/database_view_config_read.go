package app

// databaseViewConfigRead is a view's settings as the screens read them from
// what the server keeps, whoever wrote them (web/src/lib/viewConfigRead.ts
// reads them the same way, and the two change together): each filter
// group's filters and groups as lists — a group written without one, or
// with null, reads as an empty one — a filter group that is no object as
// none, and a date filter on this day, week, month or year without a count.
// A view update names the view as its writer's screen read it, so the kept
// view is read so before the two are compared: a nested filter group the
// screen wrote without its "groups" read back with an empty one, and every
// later change to that filter was refused as changed elsewhere. The settings
// given are not changed.
func databaseViewConfigRead(config map[string]any) map[string]any {
	read := make(map[string]any, len(config))
	for key, value := range config {
		read[key] = value
	}
	if value, found := config["filterGroup"]; found {
		if group := databaseViewFilterGroupRead(value); group != nil {
			read["filterGroup"] = group
		} else {
			delete(read, "filterGroup")
		}
	}
	if filters, isList := config["filters"].([]any); isList {
		readFilters := make([]any, len(filters))
		for index, filter := range filters {
			readFilters[index] = databaseViewFilterRead(filter)
		}
		read["filters"] = readFilters
	}
	if terms, isList := config["quickFilters"].([]any); isList {
		readTerms := make([]any, len(terms))
		for index, term := range terms {
			readTerms[index] = databaseViewFilterRead(term)
			if object, isObject := term.(map[string]any); isObject {
				if _, isGroup := object["conjunction"]; isGroup {
					readTerms[index] = databaseViewFilterGroupRead(object)
				}
			}
		}
		read["quickFilters"] = readTerms
	}
	return read
}

// databaseViewFilterGroupRead is a filter group with its filters and groups
// as lists, each read so; nil for what is no group.
func databaseViewFilterGroupRead(value any) map[string]any {
	group, isObject := value.(map[string]any)
	if !isObject {
		return nil
	}
	read := make(map[string]any, len(group)+2)
	for key, value := range group {
		read[key] = value
	}
	filters, _ := group["filters"].([]any)
	readFilters := make([]any, 0, len(filters))
	for _, filter := range filters {
		readFilters = append(readFilters, databaseViewFilterRead(filter))
	}
	groups, _ := group["groups"].([]any)
	readGroups := make([]any, 0, len(groups))
	for _, child := range groups {
		if readChild := databaseViewFilterGroupRead(child); readChild != nil {
			readGroups = append(readGroups, readChild)
		}
	}
	read["filters"], read["groups"] = readFilters, readGroups
	return read
}

// databaseViewFilterRead is a filter with a date relative to today in this
// day, week, month or year naming no count, as the screen's own filter
// keeps it.
func databaseViewFilterRead(value any) any {
	filter, isObject := value.(map[string]any)
	if !isObject || filter["operator"] != "relative_to_today" {
		return value
	}
	relative, isObject := filter["value"].(map[string]any)
	if !isObject || relative["direction"] != "this" {
		return value
	}
	if _, counted := relative["count"]; !counted {
		return value
	}
	uncounted := make(map[string]any, len(relative))
	for key, value := range relative {
		if key != "count" {
			uncounted[key] = value
		}
	}
	read := make(map[string]any, len(filter))
	for key, value := range filter {
		read[key] = value
	}
	read["value"] = uncounted
	return read
}

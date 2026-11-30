package app

import (
	"fmt"
	"strings"
	"time"
)

// A SQL query reads its times on the person's clock: a date's start, a
// created time and the rest come to it as their wall-clock time on the clock
// fetch gives them on (databaseSQLTimeText). SQLite's own clock is UTC's —
// DATE('now') was UTC's day, so before 09:00 in Seoul a query for today's
// rows took yesterday's (2026-11-29) — and its 'localtime' and 'utc' read the
// server's zone, which a person's times are not on. So the query runs with
// SQLite's clock as the person's, everywhere it would read the time itself:
//
//   - 'now' as the time a date function reads (DATE, TIME, DATETIME,
//     JULIANDAY, UNIXEPOCH, STRFTIME's second), written or as a param, and
//     such a function given no time at all, are the person's wall-clock time
//     as the query runs, to the millisecond;
//   - CURRENT_DATE, CURRENT_TIME and CURRENT_TIMESTAMP are its day, time and
//     both;
//   - in one call, 'utc' turns a time on the person's clock to UTC's, and
//     'localtime' turns one 'utc' made back again, by the person's offset now
//     (a zone that moves its clocks for summer takes today's offset for a
//     time in the other half); on a time already on the person's clock
//     'localtime' leaves it as it is, as SQLite does a time already local.
//
// A 'now' that is not the time itself — a text compared, or a value a table
// holds — is left as it is, as SQLite reads it.

// databaseSQLClockFunctions are the date functions by where their time is:
// the argument it is, after a format for STRFTIME.
var databaseSQLClockFunctions = map[string]int{
	"DATE": 0, "TIME": 0, "DATETIME": 0, "JULIANDAY": 0, "UNIXEPOCH": 0, "STRFTIME": 1,
}

// clock is the clock a query reads its times on: its person's, else UTC's.
func (authorized databaseSQLAuthorizedPlan) clock() *time.Location {
	if authorized.Clock == nil {
		return time.UTC
	}
	return authorized.Clock
}

// dayStarted is when the person's day at now began.
func (authorized databaseSQLAuthorizedPlan) dayStarted(now time.Time) time.Time {
	clock := authorized.clock()
	local := now.In(clock)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, clock)
}

// databaseSQLClockLayout is the person's time as SQLite reads it.
const databaseSQLClockLayout = "2006-01-02 15:04:05.000"

// databaseSQLClockCall is a parenthesis the walk is in: the date function
// it calls, if any, the argument it is at, and whether that call's time was
// turned to UTC's.
type databaseSQLClockCall struct {
	function string
	clocked  bool
	argument int
	utc      bool
}

// databaseSQLOnPersonClock gives a query's parts as it runs — its tokens
// rendered (renderDatabaseSQLTokens), with args from firstValue on as its
// params — SQLite's clock as the person's. Parts keep one for each token, as
// its result columns are named by them (databaseSQLResultNames).
func databaseSQLOnPersonClock(
	tokens []databaseSQLToken,
	parts []string,
	args []any,
	firstValue int,
	clock *time.Location,
	now time.Time,
) {
	if len(parts) != len(tokens) {
		return
	}
	wall := now.In(clock)
	_, offset := wall.Zone()
	wallText := wall.Format(databaseSQLClockLayout)
	quoted := func(text string) string { return "'" + text + "'" }
	calls := []databaseSQLClockCall{}
	value := firstValue
	for index, token := range tokens {
		var top *databaseSQLClockCall
		if len(calls) > 0 {
			top = &calls[len(calls)-1]
		}
		// A whole argument of the date function the walk is in: its place
		// past where its time is (0 for the time, 1 on for its modifiers).
		place, whole := 0, false
		if top != nil && top.clocked && index > 0 && index+1 < len(tokens) {
			before, after := tokens[index-1].Kind, tokens[index+1].Kind
			whole = (before == databaseSQLTokenLeftParen || before == databaseSQLTokenComma) &&
				(after == databaseSQLTokenComma || after == databaseSQLTokenRightParen)
			place = top.argument - databaseSQLClockFunctions[top.function]
		}
		switch token.Kind {
		case databaseSQLTokenLeftParen:
			call := databaseSQLClockCall{}
			if index > 0 && tokens[index-1].Kind == databaseSQLTokenWord {
				_, call.clocked = databaseSQLClockFunctions[tokens[index-1].Text]
				call.function = tokens[index-1].Text
			}
			calls = append(calls, call)
			// DATE() reads the time now.
			if call.clocked && call.function != "STRFTIME" && index+1 < len(tokens) &&
				tokens[index+1].Kind == databaseSQLTokenRightParen {
				parts[index] = "( " + quoted(wallText)
			}
		case databaseSQLTokenComma:
			if top != nil {
				top.argument++
			}
		case databaseSQLTokenRightParen:
			// STRFTIME(format) reads the time now too.
			if top != nil && top.clocked && top.function == "STRFTIME" && top.argument == 0 &&
				tokens[index-1].Kind != databaseSQLTokenLeftParen {
				parts[index] = ", " + quoted(wallText) + " )"
			}
			if top != nil {
				calls = calls[:len(calls)-1]
			}
		case databaseSQLTokenWord:
			if written := databaseSQLCurrentClockWord(tokens, index, wall); written != "" {
				parts[index] = quoted(written)
			}
		case databaseSQLTokenString:
			if whole {
				if replaced, changed := databaseSQLClockArgument(token.Text, place, top, wallText, offset); changed {
					parts[index] = quoted(replaced)
				}
			}
		case databaseSQLTokenParameter:
			if whole && value < len(args) {
				if text, isText := args[value].(string); isText {
					if replaced, changed := databaseSQLClockArgument(text, place, top, wallText, offset); changed {
						args[value] = replaced
					}
				}
			}
			value++
		}
	}
}

// databaseSQLClockArgument is a date function's argument on the person's
// clock: its time 'now' as their time now, a 'utc' or 'localtime' after it
// as a move by their offset, or as no move.
func databaseSQLClockArgument(text string, place int, call *databaseSQLClockCall, wallText string, offset int) (string, bool) {
	switch {
	case place == 0 && strings.EqualFold(text, "now"):
		return wallText, true
	case place > 0 && strings.EqualFold(text, "utc"):
		moved := 0
		if !call.utc {
			moved, call.utc = -offset, true
		}
		return fmt.Sprintf("%+d seconds", moved), true
	case place > 0 && strings.EqualFold(text, "localtime"):
		moved := 0
		if call.utc {
			moved, call.utc = offset, false
		}
		return fmt.Sprintf("%+d seconds", moved), true
	}
	return "", false
}

// databaseSQLCurrentClockWord is CURRENT_DATE, CURRENT_TIME or
// CURRENT_TIMESTAMP as the person's day, time or both; "" for any other
// word, or one that names a table or a result (after AS or a dot, before
// a dot).
func databaseSQLCurrentClockWord(tokens []databaseSQLToken, index int, wall time.Time) string {
	if index > 0 && (tokens[index-1].Kind == databaseSQLTokenDot ||
		tokens[index-1].Kind == databaseSQLTokenWord && (tokens[index-1].Text == "AS" || tokens[index-1].Text == "WITH")) {
		return ""
	}
	if index+1 < len(tokens) && tokens[index+1].Kind == databaseSQLTokenDot {
		return ""
	}
	switch tokens[index].Text {
	case "CURRENT_DATE":
		return wall.Format(time.DateOnly)
	case "CURRENT_TIME":
		return wall.Format(time.TimeOnly)
	case "CURRENT_TIMESTAMP":
		return wall.Format(time.DateTime)
	}
	return ""
}

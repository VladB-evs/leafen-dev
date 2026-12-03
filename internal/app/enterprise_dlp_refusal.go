package app

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// A DLP refusal says which of the policy's rules refused and, for a
// sensitive term, where: the start of the line that holds it, as it was
// written — never the term, which the organization's admins keep — so whoever
// wrote it finds the line without trying each one again (2026-12-02: a
// 21-line text was sent line by line to find the ninth). The answer carries
// the rule as its cause and the line as its reason (apiErrorBecause), for the
// screen to say in its language; the message and an agent's refusal say both.

// DLPContentRefusal is the policy refusing content for a sensitive term.
type DLPContentRefusal struct {
	// Line is the start of the line holding the term, as written; "" where
	// none is known.
	Line string
	// Unchecked is content past what one check reads, refused unread.
	Unchecked bool
}

func (refusal *DLPContentRefusal) Error() string { return errorCodeDLPPolicyBlocked }
func (refusal *DLPContentRefusal) Unwrap() error { return errDLPPolicyBlocked }

// DLPOutboundRefusal is the policy refusing an outbound action: one of the
// DLPOutbound* actions, each a rule of its own.
type DLPOutboundRefusal struct{ Action string }

func (refusal *DLPOutboundRefusal) Error() string { return errorCodeDLPPolicyBlocked }
func (refusal *DLPOutboundRefusal) Unwrap() error { return errDLPPolicyBlocked }

// dlpRefusedLineRunes is how much of a refused line its refusal quotes.
const dlpRefusedLineRunes = 48

// DLPRefusedLine is the start of the line of text that matches, as written,
// shortened to what a refusal quotes.
func DLPRefusedLine(text string, matches func(line string) bool) string {
	line := text
	for candidate := range strings.SplitSeq(text, "\n") {
		if matches(candidate) {
			line = candidate
			break
		}
	}
	// One line, its runs of spaces as one.
	line = strings.Join(strings.Fields(line), " ")
	if utf8.RuneCountInString(line) <= dlpRefusedLineRunes {
		return line
	}
	return strings.TrimSpace(string([]rune(line)[:dlpRefusedLineRunes])) + "…"
}

// The causes a DLP refusal names: the rule that refused.
const (
	dlpRefusalCauseSensitiveTerms = "sensitive_terms"
	dlpRefusalCauseUnchecked      = "unchecked"
)

// dlpOutboundRuleNames are the outbound rules as the settings name them.
var dlpOutboundRuleNames = map[string]string{
	dlpOutboundPublicSharing:   "Block public web sharing",
	dlpOutboundExternalSharing: "Block external sharing",
	dlpOutboundFileDownloads:   "Block file downloads",
	dlpOutboundExports:         "Block exports",
}

// dlpRefusalSaid is a DLP refusal's cause, reason and sentence: the rule, the
// line where a term was found, and both in words.
func dlpRefusalSaid(err error) (cause, reason, sentence string) {
	var content *DLPContentRefusal
	var outbound *DLPOutboundRefusal
	switch {
	case errors.As(err, &content) && content.Unchecked:
		return dlpRefusalCauseUnchecked, "", "The organization's data loss prevention (DLP) policy can't check this much " +
			"content at once, so it blocks it. Send it in smaller parts."
	case errors.As(err, &content) && content.Line != "":
		return dlpRefusalCauseSensitiveTerms, content.Line, fmt.Sprintf("The organization's data loss prevention (DLP) "+
			"policy blocks a sensitive term (rule: Sensitive terms) in the line beginning “%s”. Take the term out of that "+
			"line and send it again; an organization admin can say which terms the policy blocks.", content.Line)
	case errors.As(err, &outbound) && dlpOutboundRuleNames[outbound.Action] != "":
		return outbound.Action, "", fmt.Sprintf("The organization's data loss prevention (DLP) policy blocks this "+
			"(rule: %s). An organization admin can change the rule.", dlpOutboundRuleNames[outbound.Action])
	}
	return dlpRefusalCauseSensitiveTerms, "", "The organization's data loss prevention (DLP) policy blocks a sensitive " +
		"term in this content (rule: Sensitive terms). Take the term out and send it again; an organization admin can " +
		"say which terms the policy blocks."
}

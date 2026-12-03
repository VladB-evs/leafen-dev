package app

import (
	"fmt"
	"slices"
	"strings"
)

// What a form's set-up leaves out or holds wrong that needs no look at its
// database — the IDs naming it, who answers it, the form's version and words,
// its button's color, each question's ID, property and place — is said in
// one refusal, each field with why, before the form is read against its
// database: an agent learned them one refusal at a time, viewId, then
// form.version, then form.submit.buttonColor, then a question's position,
// five refusals for one form (2026-12-03). What depends on the database's
// properties (a question's kind of property, its options) is said after,
// once these hold (validateAndNormalizeForm, which checks all of it again).
// These say what that check says, in the same words, and refuse nothing it
// takes.

// formConfigureProblems are the fields of a form's set-up at fault before
// its database is read, each with why, or none.
func formConfigureProblems(input formConfigureRequest) []apiErrorField {
	problems := []apiErrorField{}
	add := func(name string, err error, allowed ...string) {
		if err != nil {
			problems = append(problems, apiErrorField{Name: name, Problem: refusalReason(err), Allowed: allowed})
		}
	}
	for _, field := range []struct{ name, value string }{
		{"mutationId", input.MutationID}, {"pageId", input.PageID}, {"dataSourceId", input.DataSourceID}, {"viewId", input.ViewID},
	} {
		_, err := formIdentifierField(field.name, field.value)
		add(field.name, err)
	}
	audiences := []string{formAudienceNone, formAudienceWorkspace, formAudienceWeb}
	if !slices.Contains(audiences, input.Audience) {
		add("audience", formInvalid("audience is %s, %s or %s", formAudienceNone, formAudienceWorkspace, formAudienceWeb), audiences...)
	}
	if _, valid := formSubmitterAccessRole(input.SubmitterAccess); input.SubmitterAccess != "" && !valid {
		add("submitterAccess", formInvalid("submitterAccess is %s, %s, %s, %s or %s, or left out to keep the form's",
			formSubmitterAccessNone, formSubmitterAccessReader, formSubmitterAccessCommentOnly, formSubmitterAccessReadAndWrite,
			formSubmitterAccessEditor))
	}
	form := input.Form
	if form.Version != 1 {
		add("form.version", formInvalid("form.version is 1"))
	}
	for _, field := range []struct {
		name, value string
		limit       int
	}{
		{"form.title", form.Title, 512}, {"form.description", form.Description, 2 * 1024}, {"form.icon", form.Icon, 2 * 1024},
		{"form.cover", form.Cover, 4 * 1024}, {"form.submit.buttonLabel", form.Submit.ButtonLabel, 512},
		{"form.submit.confirmationTitle", form.Submit.ConfirmationTitle, 512},
		{"form.submit.confirmationBody", form.Submit.ConfirmationBody, 2 * 1024},
	} {
		add(field.name, formTextField(field.name, field.value, field.limit))
	}
	if form.CoverPosition != nil && (*form.CoverPosition < 0 || *form.CoverPosition > 100) {
		add("form.coverPosition", formInvalid("form.coverPosition is from 0 (top) to 100"))
	}
	if !slices.Contains(formButtonColors, form.Submit.ButtonColor) {
		add("form.submit.buttonColor", formInvalid("form.submit.buttonColor is one of %s", strings.Join(formButtonColors, ", ")), formButtonColors...)
	}
	return append(problems, formQuestionsProblems(form.Questions)...)
}

// formQuestionsProblems are the questions' fields at fault before the
// database is read: a property and an ID each, neither another question's,
// a place of its own from 0, and not hidden and required at once.
func formQuestionsProblems(questions []formQuestion) []apiErrorField {
	problems := []apiErrorField{}
	add := func(name string, err error) {
		if err != nil {
			problems = append(problems, apiErrorField{Name: name, Problem: refusalReason(err)})
		}
	}
	properties, ids, places := map[string]bool{}, map[string]bool{}, map[int]bool{}
	for index, question := range questions {
		at := fmt.Sprintf("form.questions[%d]", index)
		propertyID, err := formIdentifierField(at+".propertyId", question.PropertyID)
		add(at+".propertyId", err)
		if err == nil && properties[propertyID] {
			add(at+".propertyId", formInvalid("%s.propertyId %q has a question already: one question a property", at, propertyID))
		}
		properties[propertyID] = true
		if question.Position < 0 || question.Position >= len(questions) || places[question.Position] {
			add(at+".position", formInvalid("%s.position is its place from 0 to %d, each question's its own", at, len(questions)-1))
		}
		places[question.Position] = true
		if question.Hidden && question.Required {
			add(at+".hidden", formInvalid("%s is hidden and required at once: a hidden question isn't required", at))
		}
		id, err := formIdentifierField(at+".id", question.ID)
		add(at+".id", err)
		if err == nil && ids[id] {
			add(at+".id", formInvalid("%s.id %q is another question's too", at, id))
		}
		ids[id] = true
		add(at+".description", formTextField(at+".description", question.Description, 2*1024))
	}
	return problems
}

package app

// Who tells the person what, as a move goes, is decided here, by when it
// comes. An agent speaks to the person where its turn meets them: the message
// it ends a turn on — the steps with them to connect Notion, the one question,
// the report — and the first line of a turn that answers them, ahead of its
// first call — the run's start, on their yes. Everything that happens while
// its turn goes on, Leafen tells the person itself: its import window shows
// every stage live, and its inbox and push say each stage of the run as the
// one before it ends, a run ending later than said, and the end or a stop
// (notion_migration_notices.go). So a move's answers leave a line for the
// person to do only for those places — first_words for the first message to
// them about the move, the backups and the road for the one question, the
// run's first line for their yes — and say the rest as facts: what an
// answer read in the middle of a turn left to do now, isolated agents kept to
// their own thinking, the scan's and backups' lines after the start, the
// first words after the sources, each later stage's line after a status —
// however it was put: the field named alone, "now, before the move is
// followed further", quoted in next, or promised in their own question
// (2026-12-01 and 12-02, Korean and Japanese).
//
// A move's answers hand the person lines of Leafen's own: the road the move
// takes (first_words) and each stage's line, with the address of their live
// view (stage_line), the run's first one with its time left. Where Leafen has
// a line in the person's language, the answer gives it in Leafen's words, to
// send as it is: told to compose such a line, agents left the address out or kept the
// line in their own thinking, and a line given in Leafen's words reached the
// person (2026-11-23, isolated agent runs). Leafen has the first words in
// every language its import screen speaks (notion_import_steps.generated.go,
// English for one without them) and the stages' lines in Korean and English.
// A line in another language than the person's is handed over as every other
// line an answer gives to carry: a line to them, in their language, carrying
// all that it says — so no sentence goes to the person to send as it is in a
// language they don't read (2026-12-01: a Japanese account's one question
// quoted the English stage line for the person, in Leafen's words).

// notionMigrationLineOwn reports whether a line of Leafen's, written in
// lineLanguage, is in the language the person reads Leafen in
// (personLanguage, by its code as personLanguageCode gives it).
func notionMigrationLineOwn(personLanguage, lineLanguage string) bool {
	return personLanguage == lineLanguage
}

// notionMigrationLineQuoted is how an answer hands the person a line of
// Leafen's written in lineLanguage, with the field that holds it where one
// does.
func notionMigrationLineQuoted(personLanguage, lineLanguage, field, line string) string {
	named := ""
	if field != "" {
		named = " (" + field + ")"
	}
	if notionMigrationLineOwn(personLanguage, lineLanguage) {
		return "in Leafen's words" + named + ": “" + line + "”"
	}
	return "in their language, carrying all that this says" + named + ": “" + line + "”"
}

// notionMigrationFieldToPerson is what is left to do with an answer's field
// that holds a line of Leafen's written in lineLanguage: the field to the
// person where it is in their language, else a line carrying all it says.
func notionMigrationFieldToPerson(personLanguage, lineLanguage, field string) string {
	if notionMigrationLineOwn(personLanguage, lineLanguage) {
		return field + " to the person"
	}
	return "a line to the person, in their language, carrying all that " + field + " says"
}

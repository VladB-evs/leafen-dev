package app

// Where an agent puts the instruction lines (agentInstructionLines) is its
// person's to choose: an agent connected to Leafen reads its MCP
// instructions in every conversation anyway, and lines in the agent's
// user-wide file change every project it works in — a developer reading the
// connect steps found them written there unasked, into the agents they use
// every day. So every place that gives the lines asks first, offering every
// project (the user-wide file) and this project only (the project's own
// file) alike, each with what it changes, and nothing is written before the
// person chooses. Lines already in a file, as they read before, are only
// brought up to date there.

// An agent whose program the answer doesn't know is told its own
// instruction file, whichever it reads, not one program's: Codex and others
// read AGENTS.md, Claude Code CLAUDE.md. The scripts made for one program
// name that program's.
const (
	agentOwnInstructionFile     = "your own user-wide instruction file, whichever you read: AGENTS.md, CLAUDE.md and the like"
	agentOwnInstructionFileHere = "that same file in the folder you work in"
)

// agentInstructionLinesAsk says so, naming the two files: the agent's
// user-wide one and the project's own.
func agentInstructionLinesAsk(everyProject, thisProject string) string {
	return "Ask your person, in their language and in one question, where these lines go — they hold no key — offering " +
		"the two alike, each with what it changes, and write them only where they choose, " + agentInstructionLinesNote +
		": in every project (" + everyProject + "), so that in every folder you search Leafen before answering about their " +
		"work; or in this project only (" + thisProject + "), so that only work in this folder does, and other projects stay " +
		"as they are. Leafen's tools work in this conversation either way:"
}

// agentInstructionLinesAskHere is the same for a connection kept to one
// folder, whose agent finds Leafen there alone: whether the lines go in
// that folder's file.
func agentInstructionLinesAskHere(thisProject string) string {
	return "Ask your person, in their language, whether these lines go in this project's " + thisProject + " — they hold " +
		"no key — so that work in this folder searches Leafen before answering about their work, and write them only on their " +
		"yes, " + agentInstructionLinesNote + ". Leafen's tools work in this folder either way:"
}

// agentInstructionLinesKept says what the lines are to an agent whose
// connection was kept: where a file holds them as they read before, these
// replace them; where none does, the person chooses as for a new one.
func agentInstructionLinesKept(everyProject, thisProject string) string {
	return "The <!-- leafen:begin --> … <!-- leafen:end --> lines that came with this connection, which hold no key, read now " +
		"as below. Where " + everyProject + " or " + thisProject + " holds them as they read before, these go in their place. " +
		"Where neither holds them, ask your person, in their language, where they go, offering the two alike: every project (" +
		everyProject + "), so you search Leafen before answering about their work in every folder, or this project only (" +
		thisProject + "); write them only where they choose:"
}

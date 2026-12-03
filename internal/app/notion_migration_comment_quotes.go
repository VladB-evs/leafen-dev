package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf16"
	"unicode/utf8"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/reearth/ygo/crdt"
)

// A discussion left on words in Notion marks those words, and a move marks
// the same words in Leafen (seen 2026-12-01 on a synthetic page: words
// chosen in a line, across a bold word's edge, the second of two equal
// words, a whole line through its block menu, words running on into the
// next line, words around a page mention — each underlined in Notion).
// Notion's comments API says only which block a discussion stands on, and
// its block API keeps no mark of it; the page's "v2" Markdown wraps each
// run of words one was left on in <span discussion-urls="discussion://
// page/block/discussion">, naming the block the run lies in — words running
// on into the next block are one discussion named in both, its comments
// listed by either block under the first. A move reads that Markdown once
// for a page whose blocks have discussions, finds each discussion's words
// in the text the move brought, and the thread's first comment names them
// as a person's does in Leafen (comment_text_anchors.go), so they are
// marked; words it doesn't find there (changed since, a table cell's or a
// caption's) leave the thread on its block unmarked, as a discussion on a
// whole block is. A tool's bundle comes through Leafen's own API, whose
// discussions are its own, and is read as before.

// notionMigrationDiscussionRun is a discussion's words in one block of a
// page's Markdown: where they start and end in the words of the block's
// line, marks and tags left out (UTF-16 units), and the words.
type notionMigrationDiscussionRun struct {
	block      string
	start, end int
	words      string
}

// notionMigrationPageDiscussions are a page's discussions on words, by
// Notion's discussion ID, each its runs in the page's order.
type notionMigrationPageDiscussions map[string][]notionMigrationDiscussionRun

var (
	notionMigrationMarkdownTag         = regexp.MustCompile(`^</?[A-Za-z][A-Za-z0-9-]*(?:\s[^<>]*)?/?>$`)
	notionMigrationDiscussionURLs      = regexp.MustCompile(`\sdiscussion-urls="([^"]*)"`)
	notionMigrationDiscussionAddresses = regexp.MustCompile(`discussion://[^/,"\s]*/([0-9A-Fa-f-]{32,36})/([0-9A-Fa-f-]{32,36})`)
	notionMigrationMarkdownEntities    = strings.NewReplacer("&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'", "&nbsp;", "\u00a0", "&amp;", "&")
)

// readNotionMigrationDiscussions reads the discussions a page's Markdown
// names, line by line.
func readNotionMigrationDiscussions(markdown string) notionMigrationPageDiscussions {
	found := notionMigrationPageDiscussions{}
	if !strings.Contains(markdown, "discussion-urls=") {
		return found
	}
	for _, line := range strings.Split(markdown, "\n") {
		if strings.Contains(line, "discussion-urls=") {
			found.readLine(line)
		}
	}
	return found
}

// readLine reads one line: its words as they show, tags, marks and a link's
// address left out and a mention one notionMigrationMentionMark, and each
// discussion span's place among them.
func (found notionMigrationPageDiscussions) readLine(line string) {
	words := []uint16{}
	put := func(text string) { words = append(words, utf16.Encode([]rune(text))...) }
	type opened struct {
		addresses string
		start     int
	}
	spans := []opened{}
	links := 0
	for index := 0; index < len(line); {
		character := line[index]
		switch {
		case character == '<':
			end := strings.IndexByte(line[index:], '>')
			tag := ""
			if end > 0 {
				tag = line[index : index+end+1]
			}
			if !notionMigrationMarkdownTag.MatchString(tag) {
				put("<")
				index++
				continue
			}
			index += len(tag)
			name := strings.ToLower(strings.Trim(strings.Fields(strings.Trim(tag, "<>/"))[0], "/"))
			if notionMigrationMentionTag(name) && !strings.HasPrefix(tag, "</") {
				// A mention is one mark, its words (a title, a name) left out.
				put(string(notionMigrationMentionMark))
				if closing := strings.Index(line[index:], "</"+name+">"); !strings.HasSuffix(tag, "/>") && closing >= 0 {
					index += closing + len("</"+name+">")
				}
				continue
			}
			switch {
			case name == "span" && !strings.HasPrefix(tag, "</"):
				addresses := ""
				if match := notionMigrationDiscussionURLs.FindStringSubmatch(tag); match != nil {
					addresses = match[1]
				}
				if !strings.HasSuffix(tag, "/>") {
					spans = append(spans, opened{addresses: addresses, start: len(words)})
				}
			case name == "span":
				if last := len(spans) - 1; last >= 0 {
					span := spans[last]
					spans = spans[:last]
					for _, address := range notionMigrationDiscussionAddresses.FindAllStringSubmatch(span.addresses, -1) {
						found.add(canonicalNotionID(address[2]), canonicalNotionID(address[1]), span.start, words)
					}
				}
			case name == "br":
				put("\n")
			}
		case character == '\\' && index+1 < len(line) && strings.IndexByte("\\`*_{}[]()<>#+-.!|~$&\"'", line[index+1]) >= 0:
			put(line[index+1 : index+2])
			index += 2
		case character == '&':
			entity := line[index:]
			if end := strings.IndexByte(entity, ';'); end > 1 && end < 8 {
				if shown := notionMigrationMarkdownEntities.Replace(entity[:end+1]); shown != entity[:end+1] {
					put(shown)
					index += end + 1
					continue
				}
			}
			put("&")
			index++
		case character == '[' && strings.Contains(line[index:], "]("):
			links++
			index++
		case character == ']' && links > 0 && strings.HasPrefix(line[index:], "]("):
			// A link's address isn't among its words.
			links--
			depth, at := 0, index+1
			for ; at < len(line); at++ {
				if line[at] == '(' {
					depth++
				} else if line[at] == ')' {
					if depth--; depth == 0 {
						break
					}
				}
			}
			index = at + 1
		case character == '$':
			// An equation's words are what it holds.
			index++
		default:
			shown, size := utf8.DecodeRuneInString(line[index:])
			put(string(shown))
			index += size
		}
	}
}

// add puts a discussion's span, from start to the words read so far, among
// its runs: one going on from the last in the same block joins it.
func (found notionMigrationPageDiscussions) add(discussion, block string, start int, words []uint16) {
	end := len(words)
	if end <= start {
		return
	}
	runs := found[discussion]
	if last := len(runs) - 1; last >= 0 && runs[last].block == block && runs[last].end == start {
		runs[last].end = end
		runs[last].words = string(utf16.Decode(words[runs[last].start:end]))
		return
	}
	found[discussion] = append(runs, notionMigrationDiscussionRun{
		block: block, start: start, end: end, words: string(utf16.Decode(words[start:end])),
	})
}

// notionMigrationBlockDiscussions are the discussions on words of the
// Notion page a block of the move stands in (pageID, Leafen's), read from
// its Markdown or remembered: none for a tool's bundle, a page Notion won't
// give the Markdown of, or one it failed to (the threads stay on their
// blocks). The error is Notion asking to wait, or the server stopping.
func notionMigrationBlockDiscussions(
	ctx context.Context, app core.App, client notionProviderClient, jobID, pageID, bundle string,
) (notionMigrationPageDiscussions, error) {
	if bundle != "" {
		return nil, nil
	}
	var source string
	err := app.DB().NewQuery(`
		SELECT [[source_id]] FROM {{leafen_notion_import_mappings}}
		WHERE [[job_id]]={:jobId} AND [[kind]] IN ('page','row') AND [[native_id]]={:pageId} LIMIT 1
	`).Bind(dbx.Params{"jobId": jobID, "pageId": pageID}).Row(&source)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	key := jobID + "\x00" + canonicalNotionID(source)
	if known, found := notionMigrationDiscussionReadings.get(key); found {
		return known, nil
	}
	answer := struct {
		Markdown string `json:"markdown"`
	}{}
	err = client.requestVersion(ctx, notionProviderMarkdownAPIVersion, http.MethodGet,
		"/v1/pages/"+url.PathEscape(source)+"/markdown?markdown_version=v2", nil, &answer)
	if _, wait := notionMigrationCommentsWaitAfter(err); wait || ctx.Err() != nil {
		return nil, err
	}
	if err != nil && !notionProviderRefused(err) {
		app.Logger().Warn("notion migration: discussions' words not read", "page", pageID, "error", err)
		return nil, nil
	}
	read := readNotionMigrationDiscussions(answer.Markdown)
	notionMigrationDiscussionReadings.put(key, read)
	return read, nil
}

// notionMigrationThreadWords is where a block discussion's first comment
// stands and the words it names, in a page's text the move brought: the
// block its words begin in (Notion's comment names it: parent) and, past
// that, the blocks they run on into, each with the words found there. None
// (an empty block) when its words aren't found where the move put them.
func notionMigrationThreadWords(
	app core.App, jobID, pageID, parent string, runs []notionMigrationDiscussionRun,
) (string, map[string]any) {
	if len(runs) == 0 {
		return "", nil
	}
	sources := make([]string, 0, len(runs))
	for _, run := range runs {
		sources = append(sources, run.block, strings.ReplaceAll(run.block, "-", ""))
	}
	encoded, _ := json.Marshal(sources)
	mapped := []struct {
		SourceID string `db:"source_id"`
		NativeID string `db:"native_id"`
	}{}
	// dropped read: where the words lie only; unread, the thread stands on its block unmarked, as before
	if err := app.DB().NewQuery(`
		SELECT [[mapping]].[[source_id]], [[mapping]].[[native_id]] FROM {{leafen_notion_import_mappings}} AS [[mapping]]
		JOIN {{leafen_blocks}} AS [[block]] ON [[block]].[[id]]=[[mapping]].[[native_id]] AND [[block]].[[page_id]]={:pageId}
		WHERE [[mapping]].[[job_id]]={:jobId} AND [[mapping]].[[kind]]='block'
			AND [[mapping]].[[source_id]] IN (SELECT [[value]] FROM json_each({:sources}))
	`).Bind(dbx.Params{"jobId": jobID, "pageId": pageID, "sources": string(encoded)}).All(&mapped); err != nil || len(mapped) == 0 {
		return "", nil
	}
	natives := map[string]string{}
	for _, row := range mapped {
		natives[canonicalNotionID(row.SourceID)] = row.NativeID
	}
	document, err := loadPageTextDocument(app, pageID)
	if err != nil {
		return "", nil
	}
	type place struct {
		block      string
		start, end int
		words      string
		first      bool
	}
	places := []place{}
	for _, run := range runs {
		native := natives[run.block]
		if native == "" || slices.ContainsFunc(places, func(known place) bool { return known.block == native }) {
			continue
		}
		text, shown, starts := notionMigrationLineWords(document.GetText(ygoBlockTextRootPrefix + native).ToDelta())
		words := utf16.Encode([]rune(run.words))
		if at, found := notionMigrationWordsAt(shown, words, run.start); found {
			start, end := starts[at], starts[at+len(words)]
			places = append(places, place{block: native, start: start, end: end,
				words: string(utf16.Decode(text[start:end])), first: run.block == canonicalNotionID(parent)})
		}
	}
	if first := slices.IndexFunc(places, func(known place) bool { return known.first }); first > 0 {
		places = append(append([]place{places[first]}, places[:first]...), places[first+1:]...)
	}
	if len(places) == 0 {
		return "", nil
	}
	quote := make([]string, 0, len(places))
	others := []commentQuoteBlock{}
	for index, known := range places {
		quote = append(quote, known.words)
		if index > 0 {
			others = append(others, commentQuoteBlock{BlockID: known.block, Start: known.start, End: known.end})
		}
	}
	anchor := map[string]any{"quote": strings.Join(quote, "\n"), "quoteStart": places[0].start, "quoteEnd": places[0].end}
	if len(others) > 0 {
		anchor["quoteBlocks"] = others
	}
	return places[0].block, anchor
}

// notionMigrationMentionMark stands for a whole mention among a line's
// words, in the Markdown's and in the text a move brought alike: the
// Markdown gives a page's mention its title and a person's their name
// without the "@" the moved text has, and a date none (seen 2026-12-02:
// <date start="…" />), so words around a mention are found by where it
// stands, not by its words, and the mark Notion lays over it lies over it
// whole.
const notionMigrationMentionMark = '\uFFFC'

// notionMigrationMentionTag says whether a Markdown tag is a mention's:
// <mention>, <date>, or the older <mention-page> and its kin.
func notionMigrationMentionTag(name string) bool {
	return name == "mention" || name == "date" || strings.HasPrefix(name, "mention-")
}

// notionMigrationLineWords are a block's text as its words stand (UTF-16
// units, as ToString gives them), the same with each mention one
// notionMigrationMentionMark (shown), and where in the text each unit of
// shown starts, its end last.
func notionMigrationLineWords(deltas []crdt.Delta) (text, shown []uint16, starts []int) {
	for _, delta := range deltas {
		content, isText := delta.Insert.(string)
		if !isText || delta.Op != crdt.DeltaOpInsert {
			continue
		}
		units := utf16.Encode([]rune(content))
		if kind, _ := delta.Attributes["mention"].(string); kind != "" && kind != "custom_emoji" {
			shown, starts = append(shown, notionMigrationMentionMark), append(starts, len(text))
		} else {
			for index := range units {
				shown, starts = append(shown, units[index]), append(starts, len(text)+index)
			}
		}
		text = append(text, units...)
	}
	return text, shown, append(starts, len(text))
}

// notionMigrationWordsAt finds words in a block's text (UTF-16 units) where
// they stand nearest where the Markdown had them: the Markdown's line may
// hold a list's mark otherwise, and words can stand twice in a line.
func notionMigrationWordsAt(text, words []uint16, near int) (int, bool) {
	best, found := 0, false
	for start := 0; len(words) > 0 && start+len(words) <= len(text); start++ {
		if !slices.Equal(text[start:start+len(words)], words) {
			continue
		}
		if !found || max(start-near, near-start) < max(best-near, near-best) {
			best, found = start, true
		}
	}
	return best, found
}

// markNotionMigrationCommentWords marks the words a moved thread's first
// comment names, as a person's thread is marked; a mark that can't be made
// leaves the thread on its block.
func markNotionMigrationCommentWords(
	app core.App, actorID string, comment commentRecord, authorize func(core.App) (commentAuthorization, error),
) {
	persistence, ok := app.Store().Get(ygoPersistenceStoreKey).(*pocketBaseYgoPersistence)
	if !ok {
		return
	}
	if err := persistence.anchorCommentText(context.Background(), actorID, comment, authorize); err != nil {
		app.Logger().Warn("notion migration: comment words not marked", "comment", comment.ID, "error", err)
	}
}

// markNotionMigrationMovedThread names, on a run again, the words of a
// thread an earlier run moved before a move named them (or left unmarked,
// its words not found then), and marks them: the thread's first comment
// (id) still on the block its words begin in, naming none, takes them as a
// new one would. A thread whose words aren't found stays as it is.
func markNotionMigrationMovedThread(
	app core.App, job storedJob, pageID, id string, comment notionProviderComment, words notionMigrationPageDiscussions,
	authorize func(core.App) (commentAuthorization, error),
) {
	runs := words[canonicalNotionID(comment.DiscussionID)]
	if len(runs) == 0 {
		return
	}
	stored := struct {
		BlockID string `db:"block_id"`
		Body    string `db:"body_json"`
	}{}
	// dropped read: a thread already marked or gone has nothing to mark; unread, it stays as it is
	if err := app.DB().NewQuery(`
		SELECT [[block_id]], [[body_json]] FROM {{leafen_comments}}
		WHERE [[id]]={:id} AND [[parent_id]]='' AND [[block_id]]!='' AND json_extract([[body_json]], '$.quoteStart') IS NULL
	`).Bind(dbx.Params{"id": id}).One(&stored); err != nil {
		return
	}
	place, anchor := notionMigrationThreadWords(app, job.ID, pageID, comment.Parent.BlockID, runs)
	parts := map[string]any{}
	if place != stored.BlockID || json.Unmarshal([]byte(stored.Body), &parts) != nil {
		return
	}
	for key, value := range anchor {
		parts[key] = value
	}
	body, err := json.Marshal(parts)
	if err != nil {
		return
	}
	if _, err := app.DB().NewQuery(`
		UPDATE {{leafen_comments}} SET [[body_json]]={:body}, [[revision]]=[[revision]]+1
		WHERE [[id]]={:id} AND json_extract([[body_json]], '$.quoteStart') IS NULL
	`).Bind(dbx.Params{"body": string(body), "id": id}).Execute(); err != nil {
		app.Logger().Warn("notion migration: comment words not named", "comment", id, "error", err)
		return
	}
	markNotionMigrationCommentWords(app, job.Owner, commentRecord{ID: id, PageID: pageID, BlockID: place, Body: body}, authorize)
}

// notionMigrationDiscussionReadings remembers the pages' discussions read
// last: a page's blocks with discussions come one after another.
var notionMigrationDiscussionReadings = &notionMigrationDiscussionMemo{readings: map[string]notionMigrationPageDiscussions{}}

const notionMigrationDiscussionMemoSize = 64

type notionMigrationDiscussionMemo struct {
	sync.Mutex
	order    []string
	readings map[string]notionMigrationPageDiscussions
}

func (memo *notionMigrationDiscussionMemo) get(key string) (notionMigrationPageDiscussions, bool) {
	memo.Lock()
	defer memo.Unlock()
	reading, known := memo.readings[key]
	return reading, known
}

func (memo *notionMigrationDiscussionMemo) put(key string, reading notionMigrationPageDiscussions) {
	memo.Lock()
	defer memo.Unlock()
	if _, known := memo.readings[key]; !known {
		memo.order = append(memo.order, key)
	}
	memo.readings[key] = reading
	for len(memo.order) > notionMigrationDiscussionMemoSize {
		delete(memo.readings, memo.order[0])
		memo.order = memo.order[1:]
	}
}

package app

import (
	"encoding/json"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// What a page is now — there or gone, in the trash itself or under a page or
// database item that is, in its 30 days after a deletion for good
// (page_deletion_hold.go), or being taken away by a deletion job
// (page_deletion_running.go) — is read in one statement: one walk from the
// page up through every page and database page above it
// (pageAncestryParentSQL), each step judged by its deletion fence and, where
// the trash is asked, by the trash's one rule (pageInTrashSQL). One statement
// sees the database at one moment, so what it says holds together: a page
// read as there is there, with the fences it and the pages above it had
// then. A page's record, its fences and its trash were read apart before:
// at the moment a deletion job took a page away, its read found the record,
// then a walk from the page already gone found no fence, and it answered
// the page as there for a millisecond or two (2026-11-30, 3 reads in 7 — the
// page in the trash, or a page under it out of it).
//
// The trash's rule is the dear part of the walk (2026-11-30, a worker's
// server: about 250 µs a page against 60 µs for the fences alone), so a read
// that asks only whether the page is gone or busy walks without it, as
// cheaply as the fences' own walk did (70 µs); one that asks its trash reads
// the fences with it, and answers the other later.
//
// A list counts the same rule in its own query instead, from the fences down
// (pageOutsideDeletionFenceSQL) and from each page up (pageOutOfTrashPathSQL).

// pageLife is a page's state as one read saw it.
type pageLife struct {
	// Found says its record was there.
	Found bool
	// Held says it, or a page above it, is in its 30 days after a deletion
	// for good.
	Held bool
	// Deleting says a deletion job is taking it, or a page above it, away.
	Deleting bool
	// TrashRootID is the page in the trash itself that holds it: the page,
	// or the nearest page above it that is; "" while it is out of the trash
	// or the read did not ask. TrashedAt is when that page went there — a
	// database page in the trash with its source or template, when that did
	// (pageTrashedAtOrSourceSQL).
	TrashRootID string
	TrashedAt   string
}

// fenced says a deletion's fence keeps the page out of everyone's sight.
func (life pageLife) fenced() bool { return life.Held || life.Deleting }

// gone says the page is not there for anyone: its record is gone, or a
// deletion's fence is on it or above it.
func (life pageLife) gone() bool { return !life.Found || life.fenced() }

// deletionRunning says a deletion job is taking the page away while no page
// on its way up is in its 30 days: the page is busy, not gone.
func (life pageLife) deletionRunning() bool { return life.Found && life.Deleting && !life.Held }

// trashEffect is the page's trash, as loadPageTrashEffects names it, from a
// read that asked it.
func (life pageLife) trashEffect(pageID string) (pageTrashEffect, bool) {
	if !life.Found || life.TrashRootID == "" {
		return pageTrashEffect{}, false
	}
	return pageTrashEffect{PageID: pageID, RootID: life.TrashRootID, TrashedAt: life.TrashedAt}, true
}

// pageLifeSQL reads the life of each page the seed condition picks
// ([[walk_page]]) as rows (page_id, trash_root, trashed_at, held, deleting),
// its trash only when trash is set: a page whose record is not there has no
// row. Each step keeps the fence of the page it reaches, and carries up the
// page in the trash it has found, so the walk keeps no step count, and a
// parent loop ends as its steps repeat.
func pageLifeSQL(seed string, trash bool) string {
	heldFence := `substr([[deletion_job_id]], 1, ` + strconv.Itoa(len(pageDeletionHoldFencePrefix)) + `) = '` +
		pageDeletionHoldFencePrefix + `'`
	fences := `MAX(` + heldFence + `) AS [[held]], MAX([[deletion_job_id]] != '' AND NOT ` + heldFence + `) AS [[deleting]]`
	// Without the trash the walk is the fences' own, as cheap as it was.
	columns, seedRoot, stepRoot := `[[page_id]], [[parent_id]], [[deletion_job_id]]`, ``, ``
	answer := `SELECT [[page_id]], '' AS [[trash_root]], ` + fences + `, '' AS [[trashed_at]]
		FROM [[life_walk]] GROUP BY [[page_id]]`
	if trash {
		columns = `[[page_id]], [[parent_id]], [[deletion_job_id]], [[trash_root]]`
		seedRoot = `, CASE WHEN ` + pageInTrashSQL("[[walk_page]]") + ` THEN [[walk_page]].[[id]] ELSE '' END`
		stepRoot = `, CASE WHEN [[life_walk]].[[trash_root]] != '' THEN [[life_walk]].[[trash_root]]
				WHEN ` + pageInTrashSQL("[[walk_page]]") + ` THEN [[walk_page]].[[id]] ELSE '' END`
		answer = `SELECT [[walked]].*, COALESCE((SELECT ` + pageTrashedAtOrSourceSQL("[[root_page]]") + `
				FROM {{leafen_pages}} [[root_page]] WHERE [[root_page]].[[id]] = [[walked]].[[trash_root]]), '') AS [[trashed_at]]
			FROM (SELECT [[page_id]], MAX([[trash_root]]) AS [[trash_root]], ` + fences + `
				FROM [[life_walk]] GROUP BY [[page_id]]) AS [[walked]]`
	}
	return `WITH RECURSIVE [[life_walk]] (` + columns + `) AS (
			SELECT [[walk_page]].[[id]], ` + pageAncestryParentSQL("[[walk_page]]") + `, [[walk_page]].[[deletion_job_id]]` + seedRoot + `
			FROM {{leafen_pages}} [[walk_page]] WHERE ` + seed + `
			UNION
			SELECT [[life_walk]].[[page_id]], ` + pageAncestryParentSQL("[[walk_page]]") + `, [[walk_page]].[[deletion_job_id]]` + stepRoot + `
			FROM [[life_walk]] JOIN {{leafen_pages}} [[walk_page]] ON [[walk_page]].[[id]] = [[life_walk]].[[parent_id]]
			WHERE [[life_walk]].[[parent_id]] != ''
		)
		` + answer
}

type storedPageLife struct {
	PageID    string `db:"page_id"`
	TrashRoot string `db:"trash_root"`
	TrashedAt string `db:"trashed_at"`
	Held      bool   `db:"held"`
	Deleting  bool   `db:"deleting"`
}

// readPageLives reads the life of each page, together in one statement, its
// trash too when trash is set; a page whose record is not there reads as not
// found.
func readPageLives(app core.App, pageIDs []string, trash bool) (map[string]pageLife, error) {
	lives := make(map[string]pageLife, len(pageIDs))
	if len(pageIDs) == 0 {
		return lives, nil
	}
	params := dbx.Params{}
	placeholders := make([]string, 0, len(pageIDs))
	for index, pageID := range pageIDs {
		name := "lifePage" + strconv.Itoa(index)
		params[name] = pageID
		placeholders = append(placeholders, "{:"+name+"}")
	}
	rows := []storedPageLife{}
	if err := app.DB().NewQuery(pageLifeSQL(`[[walk_page]].[[id]] IN (`+strings.Join(placeholders, ",")+`)`, trash)).
		Bind(params).All(&rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		lives[row.PageID] = pageLife{
			Found: true, Held: row.Held, Deleting: row.Deleting, TrashRootID: row.TrashRoot, TrashedAt: row.TrashedAt,
		}
	}
	return lives, nil
}

type pageLifeMemoKey struct {
	pageID string
	trash  bool
}

// readPageLife is whether a page is there and the deletion fences on it and
// above it, read once a read scope; one read with its trash already answers.
func readPageLife(app core.App, pageID string) (pageLife, error) {
	if holder, ok := app.(accessMemoHolder); ok {
		if entry, found := holder.accessMemo()[pageLifeMemoKey{pageID, true}]; found {
			life, _ := entry.value.(pageLife)
			return life, entry.err
		}
	}
	return readPageLifeAsking(app, pageID, false)
}

// readPageTrashLife is a page's life with its trash, read once a read scope:
// a graph read asked a page's trash for editing and for suggesting
// (2026-10-17); many may be read ahead together (primePageLivesRemembered).
func readPageTrashLife(app core.App, pageID string) (pageLife, error) {
	return readPageLifeAsking(app, pageID, true)
}

func readPageLifeAsking(app core.App, pageID string, trash bool) (pageLife, error) {
	return remembered(app, pageLifeMemoKey{pageID, trash}, func() (pageLife, error) {
		lives, err := readPageLives(app, []string{pageID}, trash)
		if err != nil {
			return pageLife{}, err
		}
		return lives[pageID], nil
	})
}

// primePageLivesRemembered reads the lives of pages, with their trash,
// together into a read scope's memo, where readPageTrashLife then finds each
// as it would have read it alone: a page's Markdown asked the trash of each
// page it names (2026-11-25: 2,100 reads for a page naming its 2,100
// sub-pages). Outside a read scope it reads nothing.
func primePageLivesRemembered(app core.App, pageIDs []string) error {
	holder, ok := app.(accessMemoHolder)
	if !ok {
		return nil
	}
	memo := holder.accessMemo()
	wanted, listed := make([]string, 0, len(pageIDs)), map[string]bool{}
	for _, pageID := range pageIDs {
		if _, known := memo[pageLifeMemoKey{pageID, true}]; !known && pageID != "" && !listed[pageID] {
			listed[pageID] = true
			wanted = append(wanted, pageID)
		}
	}
	for start := 0; start < len(wanted); start += 500 {
		part := wanted[start:min(start+500, len(wanted))]
		lives, err := readPageLives(app, part, true)
		if err != nil {
			return err
		}
		for _, pageID := range part {
			memo[pageLifeMemoKey{pageID, true}] = accessMemoEntry{value: lives[pageID]}
		}
	}
	return nil
}

// pageGoneToAccess says a page a decision read is gone for everyone (a
// deletion's fence on it or above, or its record no longer there), judged
// after its record was read, so a deletion that ended between the two reads
// counts. Its own fence is on the record it read. Where its workspace has
// deletion fences (deleting), its life tells; where it has none, the page
// was outside every fence when that was read, and is gone only if its
// record is gone since. Pages whose records were read together have it read
// together (readPagesGoneTogether).
func pageGoneToAccess(app core.App, page *core.Record, deleting bool) (bool, error) {
	if page.GetString("deletion_job_id") != "" {
		return true, nil
	}
	if err := readPagesGoneTogether(app, page.Id); err != nil {
		return false, err
	}
	if deleting {
		life, err := readPageLife(app, page.Id)
		return life.gone(), err
	}
	return remembered(app, pageRecordGoneMemoKey{page.Id}, func() (bool, error) {
		var count int
		err := app.DB().NewQuery(`SELECT COUNT(*) FROM {{leafen_pages}} WHERE [[id]] = {:pageId}`).
			Bind(dbx.Params{"pageId": page.Id}).Row(&count)
		return count == 0, err
	})
}

type pageRecordGoneMemoKey struct{ pageID string }

// A decision over many pages — a search's matches, the pages a page's body
// names, a list's pages — read each page's gone alone, one statement a page:
// a closer told 266 targets ahead asked 108 more than one told 50
// (2026-12-01). Pages whose records one read took together
// (primeRecordsRemembered) have it read together instead, when a decision
// first asks it of one of them, in a statement for those whose workspace has
// no deletion fence and one for their lives where it has. Each is read as
// its own decision reads it, after its record and its workspace's fences
// were read: a page whose workspace's fences no decision has read yet waits
// for a later one, and is read alone if none takes it.

// pagesReadTogether are the pages whose records one read took together,
// those whose gone is not read yet.
type pagesReadTogether struct{ waiting []string }

type pagesReadTogetherMemoKey struct{ pageID string }

// rememberPagesReadTogether keeps, in a read scope's memo, that one read took
// these pages' records together. A database item's page is judged through
// the page above it (authorizeRowPageRecord), by its own life only where its
// own shares or its own rule admit it.
func rememberPagesReadTogether(memo map[any]accessMemoEntry, records []*core.Record) {
	group := &pagesReadTogether{}
	for _, record := range records {
		if !isDatabaseRowPageRecord(record) {
			group.waiting = append(group.waiting, record.Id)
		}
	}
	if len(group.waiting) < 2 {
		return
	}
	for _, pageID := range group.waiting {
		memo[pagesReadTogetherMemoKey{pageID}] = accessMemoEntry{value: group}
	}
}

// readPagesGoneTogether reads what pageGoneToAccess asks of each page read
// together with this one into the read scope's memo.
func readPagesGoneTogether(app core.App, pageID string) error {
	holder, ok := app.(accessMemoHolder)
	if !ok {
		return nil
	}
	memo := holder.accessMemo()
	group, _ := memo[pagesReadTogetherMemoKey{pageID}].value.(*pagesReadTogether)
	if group == nil || len(group.waiting) == 0 {
		return nil
	}
	counted, walked, waiting := []string{}, []string{}, []string{}
	for _, id := range group.waiting {
		page, _ := memo[recordMemoKey{collection: pagesCollection, id: id}].value.(*core.Record)
		if page == nil || page.GetString("deletion_job_id") != "" {
			// Its own fence answers it.
			continue
		}
		entry, read := memo[pageFencesMemoKey{workspaceID: page.GetString("workspace")}]
		fences, _ := entry.value.(pageFences)
		_, lifeRead := memo[pageLifeMemoKey{id, true}]
		if _, alone := memo[pageLifeMemoKey{id, false}]; alone {
			lifeRead = true
		}
		_, countRead := memo[pageRecordGoneMemoKey{id}]
		switch {
		case !read || entry.err != nil:
			waiting = append(waiting, id)
		case fences.Deleting && !lifeRead:
			walked = append(walked, id)
		case !fences.Deleting && !countRead:
			counted = append(counted, id)
		}
	}
	group.waiting = waiting
	if len(counted) > 0 {
		encoded, err := json.Marshal(counted)
		if err != nil {
			return err
		}
		there := []string{}
		if err := app.DB().NewQuery(`SELECT [[id]] FROM {{leafen_pages}}
			WHERE [[id]] IN (SELECT [[value]] FROM json_each({:ids}))`).
			Bind(dbx.Params{"ids": string(encoded)}).Column(&there); err != nil {
			return err
		}
		found := make(map[string]bool, len(there))
		for _, id := range there {
			found[id] = true
		}
		for _, id := range counted {
			memo[pageRecordGoneMemoKey{id}] = accessMemoEntry{value: !found[id]}
		}
	}
	if len(walked) > 0 {
		lives, err := readPageLives(app, walked, false)
		if err != nil {
			return err
		}
		for _, id := range walked {
			memo[pageLifeMemoKey{id, false}] = accessMemoEntry{value: lives[id]}
		}
	}
	return nil
}

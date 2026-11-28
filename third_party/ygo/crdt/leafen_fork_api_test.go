package crdt_test

// Tests of the functions Leafen's fork adds to crdt (LEAFEN_UPSTREAM.md),
// through their public API: what each promises its callers.

import (
	"bytes"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/reearth/ygo/crdt"
)

// collectUpdates keeps every update doc commits, in order.
func collectUpdates(doc *crdt.Doc) *[][]byte {
	updates := &[][]byte{}
	doc.OnUpdate(func(update []byte, _ any) {
		*updates = append(*updates, append([]byte(nil), update...))
	})
	return updates
}

func applyTo(t *testing.T, doc *crdt.Doc, update []byte) {
	t.Helper()
	if err := crdt.ApplyUpdateV1(doc, update, nil); err != nil {
		t.Fatal(err)
	}
}

// mentionDoc holds "see alice" in the root text "body", "alice" written as a
// formatted insert with the attribute mention=u1.
func mentionDoc() *crdt.Doc {
	doc := crdt.New(crdt.WithClientID(1))
	text := doc.GetText("body")
	doc.Transact(func(txn *crdt.Transaction) {
		text.Insert(txn, 0, "see ", nil)
		text.Insert(txn, 4, "alice", crdt.Attributes{"mention": "u1"})
	})
	return doc
}

func TestLeafenRewriteTextRunsV1_RewritesTextInPlace(t *testing.T) {
	for _, held := range []bool{true, false} {
		doc := mentionDoc()
		update := crdt.EncodeStateAsUpdateV1(doc, nil)
		// Told by the document holding the text, or by the update alone.
		var told *crdt.Doc
		if held {
			told = doc
		}
		runs := map[string]crdt.TextRun{}
		out, err := crdt.RewriteTextRunsV1(told, update, func(run crdt.TextRun) (string, bool) {
			runs[run.Text] = run
			if run.Attributes["mention"] == "u1" {
				return strings.Repeat("*", len(run.Text)), true
			}
			return "", false
		})
		if err != nil {
			t.Fatal(err)
		}
		mention, plain := runs["alice"], runs["see "]
		if mention.Root != "body" || !reflect.DeepEqual(mention.Attributes, map[string]any{"mention": "u1"}) {
			t.Fatalf("held=%v: the mention's run is %+v", held, mention)
		}
		if plain.Root != "body" || len(plain.Attributes) != 0 {
			t.Fatalf("held=%v: the plain run is %+v", held, plain)
		}
		reader := crdt.New()
		applyTo(t, reader, out)
		if got := reader.GetText("body").ToString(); got != "see *****" {
			t.Fatalf("held=%v: the rewritten update reads %q", held, got)
		}
		// The structs keep their IDs, clocks and lengths.
		if !reflect.DeepEqual(reader.StateVector(), doc.StateVector()) {
			t.Fatalf("held=%v: state vector %v, not %v", held, reader.StateVector(), doc.StateVector())
		}
	}
}

func TestLeafenRewriteTextRunsV1_KeepsLengthsAndAnUnchangedUpdate(t *testing.T) {
	doc := mentionDoc()
	update := crdt.EncodeStateAsUpdateV1(doc, nil)
	for name, rewrite := range map[string]func(crdt.TextRun) (string, bool){
		"another length": func(run crdt.TextRun) (string, bool) { return run.Text + "!", true },
		"no change":      func(run crdt.TextRun) (string, bool) { return run.Text, true },
		"declined":       func(crdt.TextRun) (string, bool) { return "xxxxx", false },
	} {
		out, err := crdt.RewriteTextRunsV1(doc, update, rewrite)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != len(update) || &out[0] != &update[0] {
			t.Fatalf("%s: the update itself didn't come back", name)
		}
	}
}

func TestLeafenUpdateRootsV1_NamesTheRootsAnUpdateWrites(t *testing.T) {
	doc := crdt.New(crdt.WithClientID(1))
	updates := collectUpdates(doc)
	doc.Transact(func(txn *crdt.Transaction) {
		txn.GetText("b").Insert(txn, 0, "x", nil)
		txn.GetMap("a").Set(txn, "k", "v")
	})
	doc.Transact(func(txn *crdt.Transaction) { txn.GetText("b").Insert(txn, 1, "y", nil) })
	doc.Transact(func(txn *crdt.Transaction) { txn.GetText("c").Insert(txn, 0, "z", nil) })
	first, follows, later := (*updates)[0], (*updates)[1], (*updates)[2]

	roots := func(held *crdt.Doc, update []byte) []string {
		t.Helper()
		named, err := crdt.UpdateRootsV1(held, update)
		if err != nil {
			t.Fatal(err)
		}
		return named
	}
	if got := roots(nil, first); !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("the first update names %q", got)
	}
	// "y" follows "x": the update alone doesn't place it; a document
	// holding "x" does.
	if got := roots(nil, follows); len(got) != 0 {
		t.Fatalf("an item the update doesn't place is named %q", got)
	}
	holder := crdt.New()
	applyTo(t, holder, first)
	if got := roots(holder, follows); !slices.Equal(got, []string{"b"}) {
		t.Fatalf("with the text it follows held, the update names %q", got)
	}
	// An update a document can't integrate yet, its client's earlier items
	// missing, is still named by where its own structs place it.
	if got := roots(crdt.New(), later); !slices.Equal(got, []string{"c"}) {
		t.Fatalf("an update stored ahead of what it builds on names %q", got)
	}
}

func TestLeafenTransactionChangedKeys(t *testing.T) {
	doc := crdt.New()
	m, untouched := doc.GetMap("m"), doc.GetMap("other")
	doc.Transact(func(txn *crdt.Transaction) {
		m.Set(txn, "keep", 1)
		m.Set(txn, "gone", 2)
		untouched.Set(txn, "x", 3)
	})
	replica := crdt.New()
	replicaMap := replica.GetMap("m")
	applyTo(t, replica, crdt.EncodeStateAsUpdateV1(doc, nil))

	var keys, others, none []string
	doc.OnAfterTransaction(func(txn *crdt.Transaction) {
		keys, others, none = txn.ChangedKeys(m), txn.ChangedKeys(untouched), txn.ChangedKeys(nil)
		slices.Sort(keys)
	})
	updates := collectUpdates(doc)
	doc.Transact(func(txn *crdt.Transaction) {
		m.Set(txn, "new", 4)
		m.Delete(txn, "gone")
	})
	if !slices.Equal(keys, []string{"gone", "new"}) || len(others) != 0 || none != nil {
		t.Fatalf("ChangedKeys answered %q, %q for an untouched map and %q for nil", keys, others, none)
	}

	// An applied update names the keys it wrote and deleted too.
	var applied []string
	replica.OnAfterTransaction(func(txn *crdt.Transaction) {
		applied = txn.ChangedKeys(replicaMap)
		slices.Sort(applied)
	})
	applyTo(t, replica, (*updates)[0])
	if !slices.Equal(applied, []string{"gone", "new"}) {
		t.Fatalf("an applied update names %q", applied)
	}
}

func TestLeafenTransactionChangedRoots(t *testing.T) {
	doc := crdt.New()
	text, list := doc.GetText("t"), doc.GetArray("list")
	nested := crdt.NewMapPrelim()
	doc.Transact(func(txn *crdt.Transaction) {
		text.Insert(txn, 0, "abc", nil)
		list.PushType(txn, nested)
		txn.GetMap("untouched").Set(txn, "k", "v")
	})
	replica := crdt.New()
	applyTo(t, replica, crdt.EncodeStateAsUpdateV1(doc, nil))

	var roots []string
	doc.OnAfterTransaction(func(txn *crdt.Transaction) {
		roots = txn.ChangedRoots()
		slices.Sort(roots)
	})
	updates := collectUpdates(doc)
	// A change inside a nested type names the root holding it.
	doc.Transact(func(txn *crdt.Transaction) { nested.Set(txn, "k", "v") })
	if !slices.Equal(roots, []string{"list"}) {
		t.Fatalf("a nested map's change names %q", roots)
	}
	// A deletion alone names its root too.
	doc.Transact(func(txn *crdt.Transaction) { text.Delete(txn, 0, 1) })
	if !slices.Equal(roots, []string{"t"}) {
		t.Fatalf("a deletion names %q", roots)
	}

	var applied []string
	replica.OnAfterTransaction(func(txn *crdt.Transaction) {
		applied = append(applied, txn.ChangedRoots()...)
	})
	for _, update := range *updates {
		applyTo(t, replica, update)
	}
	slices.Sort(applied)
	if !slices.Equal(applied, []string{"list", "t"}) {
		t.Fatalf("the applied updates name %q", applied)
	}
}

func TestLeafenWithTextRoots_ReportsTextBeforeAnyoneReadsIt(t *testing.T) {
	source := crdt.New()
	source.Transact(func(txn *crdt.Transaction) { txn.GetText("block:1").Insert(txn, 0, "hi", nil) })
	update := crdt.EncodeStateAsUpdateV1(source, nil)

	changes := func(doc *crdt.Doc) []crdt.TextChange {
		var details crdt.UpdateDetails
		unsubscribe := doc.OnUpdateDetails(func(got crdt.UpdateDetails) { details = got })
		defer unsubscribe()
		applyTo(t, doc, update)
		return details.TextChanges
	}
	withRoots := crdt.New(crdt.WithTextRoots(func(name string) bool { return strings.HasPrefix(name, "block:") }))
	if got := changes(withRoots); !reflect.DeepEqual(got, []crdt.TextChange{{Name: "block:1"}}) {
		t.Fatalf("with the text roots named, the update's text changes are %+v", got)
	}
	if got := withRoots.GetText("block:1").ToString(); got != "hi" {
		t.Fatalf("the text root reads %q", got)
	}
	// Without the option, a root nobody has read yet isn't known as text.
	if got := changes(crdt.New()); len(got) != 0 {
		t.Fatalf("without the option, the update's text changes are %+v", got)
	}
}

func TestLeafenEncodeStateAsUpdateV1Shared(t *testing.T) {
	doc := crdt.New()
	text := doc.GetText("t")
	doc.Transact(func(txn *crdt.Transaction) { text.Insert(txn, 0, "a", nil) })
	first, second := crdt.EncodeStateAsUpdateV1Shared(doc), crdt.EncodeStateAsUpdateV1Shared(doc)
	if &first[0] != &second[0] {
		t.Fatal("two calls with no change between encoded twice")
	}
	if !bytes.Equal(first, crdt.EncodeStateAsUpdateV1(doc, nil)) {
		t.Fatal("the shared encoding isn't the whole state's")
	}
	// A sync reply with nothing new leaves the store as it was.
	applyTo(t, doc, crdt.EncodeStateAsUpdateV1(doc, nil))
	if again := crdt.EncodeStateAsUpdateV1Shared(doc); &again[0] != &first[0] {
		t.Fatal("an update the document held already dropped the shared encoding")
	}
	doc.Transact(func(txn *crdt.Transaction) { text.Insert(txn, 1, "b", nil) })
	changed := crdt.EncodeStateAsUpdateV1Shared(doc)
	if bytes.Equal(changed, first) || !bytes.Equal(changed, crdt.EncodeStateAsUpdateV1(doc, nil)) {
		t.Fatal("after a change the shared encoding isn't the new state's")
	}
}

func TestLeafenEncodeChangesSinceV1(t *testing.T) {
	doc := crdt.New(crdt.WithClientID(1))
	text := doc.GetText("t")
	doc.Transact(func(txn *crdt.Transaction) { text.Insert(txn, 0, "abcdef", nil) })
	doc.Transact(func(txn *crdt.Transaction) { text.Delete(txn, 0, 1) })
	atMark := crdt.New()
	applyTo(t, atMark, crdt.EncodeStateAsUpdateV1(doc, nil))
	mark := crdt.MarkChanges(doc)

	// Nothing since the mark: no structs and none of the earlier deletions,
	// which an update against the mark's state vector still carries.
	empty := crdt.EncodeStateAsUpdateV1(crdt.New(), nil)
	if since := crdt.EncodeChangesSinceV1(doc, mark); !bytes.Equal(since, empty) {
		t.Fatalf("with nothing changed, the changes since the mark are %v", since)
	}
	if whole := crdt.EncodeStateAsUpdateV1(doc, mark.StateVector()); bytes.Equal(whole, empty) {
		t.Fatal("the state against the mark's state vector carries no deletions")
	}

	doc.Transact(func(txn *crdt.Transaction) {
		text.Insert(txn, 5, "g", nil)
		text.Delete(txn, 0, 1)
	})
	applyTo(t, atMark, crdt.EncodeChangesSinceV1(doc, mark))
	if got, want := atMark.GetText("t").ToString(), text.ToString(); got != want || want != "cdefg" {
		t.Fatalf("the changes since the mark bring %q, not %q", got, want)
	}
}

func TestLeafenRewriteUpdateV1(t *testing.T) {
	doc := crdt.New(crdt.WithClientID(1))
	m := doc.GetMap("m")
	doc.Transact(func(txn *crdt.Transaction) {
		m.Set(txn, "owner", "alice")
		m.Set(txn, "people", []any{"alice", "bob"})
		m.Set(txn, "roles", map[string]any{"alice": "editor"})
		m.Set(txn, "alice", "a key")
		txn.GetText("t").Insert(txn, 0, "alice", nil)
	})
	out, err := crdt.RewriteUpdateV1(crdt.EncodeStateAsUpdateV1(doc, nil), func(value string) (string, bool) {
		if value == "alice" {
			return "carol", true
		}
		return "", false
	})
	if err != nil {
		t.Fatal(err)
	}
	reader := crdt.New()
	applyTo(t, reader, out)
	got := reader.GetMap("m")
	for key, want := range map[string]any{
		"owner": "carol", "people": []any{"carol", "bob"}, "roles": map[string]any{"carol": "editor"}, "carol": "a key",
	} {
		if value, _ := got.Get(key); !reflect.DeepEqual(value, want) {
			t.Fatalf("%s reads %#v, not %#v", key, value, want)
		}
	}
	if _, kept := got.Get("alice"); kept {
		t.Fatal("the map key alice wasn't rewritten")
	}
	// A text's characters stay; the structs keep their IDs and clocks.
	if text := reader.GetText("t").ToString(); text != "alice" {
		t.Fatalf("the text reads %q", text)
	}
	if !reflect.DeepEqual(reader.StateVector(), doc.StateVector()) {
		t.Fatalf("state vector %v, not %v", reader.StateVector(), doc.StateVector())
	}
}

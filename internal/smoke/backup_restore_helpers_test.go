package smoke

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"maps"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	backupFileName    = "backup-note.txt"
	backupFileText    = "A file the backup tests uploaded, to come back whole from a backup.\n"
	backupMemberEmail = "member@backup-test.example"
	backupMemberName  = "Backup Member"
)

// backupWalk is the core path's walk with what the backup tests add to the
// data before backing it up: a file in the page and a second account.
type backupWalk struct {
	*walk
	file     backupStoredFile
	memberID string
}

// newBackupWalk is a walk on its own folder and the smoke ports.
func newBackupWalk(t *testing.T) *backupWalk {
	t.Helper()
	if testing.Short() {
		t.Skip("the backup walks start the server program; skipped with -short")
	}
	w := &walk{owner: t, program: program(t), root: t.TempDir()}
	w.port, w.door = ports(t)
	return &backupWalk{walk: w}
}

// backupStep is one named step of a walk.
type backupStep struct {
	name string
	run  func(*testing.T)
}

// walkBackup runs the steps in turn; a step that fails stops the walk.
func walkBackup(t *testing.T, steps []backupStep) {
	t.Helper()
	for _, each := range steps {
		if !t.Run(each.name, each.run) {
			t.Fatalf("the walk stopped at %s", each.name)
		}
	}
}

// dataSteps make the data every backup test carries: the first run, the
// agent's connection, a page with its text, a database with its row, a file
// in the page and a second account.
func (b *backupWalk) dataSteps() []backupStep {
	return []backupStep{
		{"FirstSetupByCommand", b.firstSetupByCommand},
		{"AgentConnectsAfterYes", b.agentConnectsAfterYes},
		{"PageThroughAPI", b.pageThroughAPI},
		{"PageTextThroughAPI", b.pageTextThroughAPI},
		{"DatabaseThroughAPI", b.databaseThroughAPI},
		{"FileInThePage", b.fileInThePage},
		{"SecondAccount", b.secondAccount},
	}
}

type backupStoredFile struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	ContentType string `json:"contentType"`
	SHA256      string `json:"sha256"`
}

// fileInThePage uploads a file to the page and puts it in a file block, as
// a file dropped on a page is kept.
func (b *backupWalk) fileInThePage(t *testing.T) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range map[string]string{
		"requestId": "backup-file-" + newID(t), "workspaceId": b.workspaceID, "pageId": b.pageID,
	} {
		if err := form.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	part, err := form.CreateFormFile("file", backupFileName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte(backupFileText)); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	status, raw := sendBackupRequest(t, http.MethodPost, b.server.origin+apiPath+"/files", b.key,
		form.FormDataContentType(), &body)
	if status != http.StatusCreated && status != http.StatusOK {
		t.Fatalf("POST /files answered %d: %.300s", status, raw)
	}
	readJSON(t, string(raw), &b.file, "POST /files")
	sum := sha256.Sum256([]byte(backupFileText))
	if b.file.ID == "" || b.file.Size != int64(len(backupFileText)) || b.file.SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("POST /files answered %+v", b.file)
	}
	block := newID(t)
	var receipt mutationReceipt
	api(t, b.server.origin, b.key, http.MethodPost, "/pages/"+b.pageID+"/content-graph/mutations", map[string]any{
		"mutationId": "backup-file-" + block,
		"operations": []any{map[string]any{"kind": "upsertBlock", "block": map[string]any{
			"id": block, "parentId": nil, "afterId": nil, "position": "a2", "type": "file",
			"content": map[string]any{"fileId": b.file.ID, "name": b.file.Name, "size": b.file.Size,
				"contentType": b.file.ContentType, "sha256": b.file.SHA256},
		}}},
	}, &receipt, http.StatusCreated, http.StatusOK)
	if receipt.Counts.Blocks != 1 {
		t.Fatalf("the file block's mutation wrote %d blocks", receipt.Counts.Blocks)
	}
	b.fileComesBackWhole(t, b.server.origin)
}

// fileComesBackWhole reads the file back and checks it is the one uploaded,
// in its page's file block.
func (b *backupWalk) fileComesBackWhole(t *testing.T, origin string) {
	t.Helper()
	status, raw := sendBackupRequest(t, http.MethodGet, origin+apiPath+"/files/"+b.file.ID, b.key, "", nil)
	if status != http.StatusOK || string(raw) != backupFileText {
		t.Fatalf("GET /files/{id} answered %d with %q", status, raw)
	}
	if !slices.Contains(graphBlockTypes(t, origin, b.key, b.pageID), "file") {
		t.Fatal("the page's content graph has no file block")
	}
}

type backupAccount struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	Administrator bool   `json:"administrator"`
}

// secondAccount makes an account for another person as the server's
// administrator does, through the agent.
func (b *backupWalk) secondAccount(t *testing.T) {
	var made struct {
		Account backupAccount `json:"account"`
	}
	api(t, b.server.origin, b.key, http.MethodPost, "/admin/accounts",
		map[string]any{"email": backupMemberEmail, "name": backupMemberName}, &made, http.StatusCreated)
	if made.Account.ID == "" || made.Account.Email != backupMemberEmail {
		t.Fatalf("POST /admin/accounts answered %+v", made.Account)
	}
	b.memberID = made.Account.ID
	b.accountsAreThere(t, b.server.origin)
}

// accountsAreThere checks the server lists both accounts: the first
// administrator and the second person's.
func (b *backupWalk) accountsAreThere(t *testing.T, origin string) {
	t.Helper()
	var list struct {
		Items []backupAccount `json:"items"`
	}
	api(t, origin, b.key, http.MethodGet, "/admin/accounts", nil, &list, http.StatusOK)
	administrator := slices.ContainsFunc(list.Items, func(each backupAccount) bool {
		return each.Name == personName && each.Administrator
	})
	member := slices.ContainsFunc(list.Items, func(each backupAccount) bool {
		return each.ID == b.memberID && each.Email == backupMemberEmail && each.Name == backupMemberName && !each.Administrator
	})
	if !administrator || !member {
		t.Fatalf("the server's accounts are %+v", list.Items)
	}
}

// dataIsThere checks a server has all the data the walk made: the first
// administrator, the agent's connection, the page with its text, the
// database with its row, the file and both accounts.
func (b *backupWalk) dataIsThere(t *testing.T, dir string) {
	t.Helper()
	var status setupStatus
	leafenJSON(t, b.program, dir, b.door, &status, "setup", "status", "--json")
	if !status.Facts.Configured || status.Facts.Administrator != personName {
		t.Fatalf("setup status answered %+v", status)
	}
	var page struct {
		Title string `json:"title"`
	}
	api(t, b.server.origin, b.key, http.MethodGet, "/pages/"+b.pageID, nil, &page, http.StatusOK)
	if page.Title != pageTitle {
		t.Fatalf("the page's title is %q", page.Title)
	}
	if _, content := fetchPage(t, connectMCP(t, b.mcpURL, b.key), b.pageID); !strings.Contains(content, paragraphText) {
		t.Fatalf("the page's content is %q", content)
	}
	if titles := b.rowTitles(t, b.server.origin); !slices.Equal(titles, []string{rowTitle}) {
		t.Fatalf("the database's query answered the rows %q", titles)
	}
	b.fileComesBackWhole(t, b.server.origin)
	b.accountsAreThere(t, b.server.origin)
}

// restoreDoctored restores into dir and has the doctor look at it.
func (b *backupWalk) restoreDoctored(t *testing.T, dir, input, receipt string) {
	t.Helper()
	var restored struct {
		Status string `json:"status"`
		SHA256 string `json:"sha256"`
	}
	leafenJSON(t, b.program, dir, b.door, &restored, "restore", "--input", input, "--sha256", receipt)
	if restored.Status != "restored" || restored.SHA256 != receipt {
		t.Fatalf("restore answered %+v", restored)
	}
	var doctor struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	leafenJSON(t, b.program, dir, b.door, &doctor, "doctor")
	if doctor.Status != "ok" {
		t.Fatalf("the doctor found the restored folder %q: %s", doctor.Status, doctor.Reason)
	}
}

// refusedRestore runs a restore that must be refused, saying why in the
// words given, and checks it left the folder as it found it: one that wasn't
// there isn't made, and one that was holds what it held, each file as it was.
func (b *backupWalk) refusedRestore(t *testing.T, dir, why string, args ...string) {
	t.Helper()
	before := backupFolderState(t, dir)
	out, err := tryLeafen(b.program, dir, b.door, append([]string{"restore"}, args...)...)
	if err == nil {
		t.Fatalf("restore %s was taken, answering %s", strings.Join(args, " "), out)
	}
	if !strings.Contains(err.Error(), "LEAFEN_RESTORE_FAILED") || !strings.Contains(err.Error(), why) {
		t.Fatalf("restore %s was refused without saying %q: %v", strings.Join(args, " "), why, err)
	}
	if after := backupFolderState(t, dir); !maps.Equal(before, after) {
		t.Fatalf("the refused restore changed %s: it held %v, and holds %v", dir, backupStateNames(before), backupStateNames(after))
	}
}

// backupFolderState is each entry under dir, a folder by its name and a file by
// its name and content's SHA-256; nil when dir isn't there.
func backupFolderState(t *testing.T, dir string) map[string]string {
	t.Helper()
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	state := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil // gone while it was read: a running server's scratch
		} else if err != nil {
			return err
		}
		name, err := filepath.Rel(dir, path)
		if err != nil || entry.IsDir() {
			state[name+"/"] = ""
			return err
		}
		raw, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		sum := sha256.Sum256(raw)
		state[name] = hex.EncodeToString(sum[:])
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func backupStateNames(state map[string]string) []string {
	return slices.Sorted(maps.Keys(state))
}

// backupReceiptOf is a file's SHA-256, as a backup's receipt gives it.
func backupReceiptOf(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// backupOtherReceipt is a well-formed receipt that isn't the one given.
func backupOtherReceipt(receipt string) string {
	last := "0"
	if strings.HasSuffix(receipt, "0") {
		last = "1"
	}
	return receipt[:len(receipt)-1] + last
}

// damagedBackupZip copies a backup with one byte of its database's packed content
// changed, as a disk or a copy can damage a file, and answers the copy's
// path. Not every byte of packed content changes what it unpacks to, so the
// byte is one that does.
func damagedBackupZip(t *testing.T, backup, output string) string {
	t.Helper()
	raw, err := os.ReadFile(backup)
	if err != nil {
		t.Fatal(err)
	}
	whole, err := unpackedBackupDatabase(raw)
	if err != nil {
		t.Fatalf("the backup %s doesn't unpack: %v", backup, err)
	}
	archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	database := archive.File[slices.IndexFunc(archive.File, func(file *zip.File) bool { return file.Name == "data.db" })]
	start, err := database.DataOffset()
	if err != nil {
		t.Fatal(err)
	}
	for at := start + int64(database.CompressedSize64/2); at < start+int64(database.CompressedSize64); at++ {
		raw[at] ^= 0xff
		if unpacked, err := unpackedBackupDatabase(raw); err != nil || unpacked != whole {
			writeBackupFile(t, output, raw)
			return output
		}
		raw[at] ^= 0xff
	}
	t.Fatalf("no byte of the backup's packed database changes it")
	return ""
}

// unpackedBackupDatabase is the SHA-256 of a backup's data.db as it unpacks.
func unpackedBackupDatabase(raw []byte) ([sha256.Size]byte, error) {
	var sum [sha256.Size]byte
	archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return sum, err
	}
	index := slices.IndexFunc(archive.File, func(file *zip.File) bool { return file.Name == "data.db" })
	if index < 0 {
		return sum, errors.New("no data.db")
	}
	reader, err := archive.File[index].Open()
	if err != nil {
		return sum, err
	}
	defer reader.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, reader); err != nil {
		return sum, err
	}
	copy(sum[:], hash.Sum(nil))
	return sum, nil
}

// cutBackupZip copies the first half of a backup, as a copy cut off part way.
func cutBackupZip(t *testing.T, backup, output string) string {
	t.Helper()
	raw, err := os.ReadFile(backup)
	if err != nil {
		t.Fatal(err)
	}
	writeBackupFile(t, output, raw[:len(raw)/2])
	return output
}

func writeBackupFile(t *testing.T, path string, raw []byte) {
	t.Helper()
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

// sendBackupRequest sends one request with a body of the type given and
// answers its status and body.
func sendBackupRequest(t *testing.T, method, url, key, kind string, body io.Reader) (int, []byte) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), requestWait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		t.Fatal(err)
	}
	if kind != "" {
		req.Header.Set("Content-Type", kind)
	}
	req.Header.Set("Authorization", "Bearer "+key)
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, raw
}

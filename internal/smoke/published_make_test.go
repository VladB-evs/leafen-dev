package smoke

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// publishedFolder is what testdata/published/<version>/made.json says of the
// data folder beside it (data.tar.gz): which published version made it and
// how, and what the core path wrote into it there.
type publishedFolder struct {
	Version  string `json:"version"`
	Build    string `json:"build"`
	Schema   int    `json:"schema"`
	MadeFrom string `json:"madeFrom"`
	MadeAt   string `json:"madeAt"`

	WorkspaceID     string `json:"workspaceId"`
	PageID          string `json:"pageId"`
	DataSourceID    string `json:"dataSourceId"`
	TitlePropertyID string `json:"titlePropertyId"`
	// The agent's key, which opens only this synthetic folder. A key lives a
	// year (the connect command's default), so the check uses it until
	// KeyEndsAt and connects the agent again after that.
	AgentKey  string `json:"agentKey"`
	KeyEndsAt string `json:"keyEndsAt"`
}

// TestMakePublishedFolder makes the data folder TestPublishedDataCarriesOver
// opens for one published version, when a maintainer asks for it as that
// version comes out — it is skipped otherwise:
//
//	LEAFEN_SMOKE_BINARY=<the published version's program> \
//	LEAFEN_SMOKE_MAKE_PUBLISHED="<how that program was made>" \
//	go test -count=1 -run TestMakePublishedFolder ./internal/smoke
//
// It walks the core path's first steps with that program on an empty
// folder — the first run by commands, an agent connected after its person's
// yes, a page with a paragraph and a database with a row through the API —
// stops it, and keeps the folder as testdata/published/<version>/data.tar.gz
// with made.json beside it. Everything in it is made up here: no person's
// data, and the agent's connection is made as in the published image's
// container (LEAFEN_CONTAINER_RUNTIME=1), so its name carries no computer's
// name.
func TestMakePublishedFolder(t *testing.T) {
	madeFrom := strings.TrimSpace(os.Getenv("LEAFEN_SMOKE_MAKE_PUBLISHED"))
	if madeFrom == "" {
		t.Skip("set LEAFEN_SMOKE_MAKE_PUBLISHED (and LEAFEN_SMOKE_BINARY) to make a published version's data folder")
	}
	w := &walk{owner: t, program: program(t), root: t.TempDir()}
	w.port, w.door = ports(t)
	steps := []struct {
		name string
		run  func(*testing.T)
	}{
		{"ServeEmptyFolder", w.serveEmptyFolder},
		{"FirstSetupByCommand", w.firstSetupByCommand},
		{"AgentConnectsAfterYes", func(t *testing.T) {
			// Only the command: the server runs as a program on its computer.
			t.Setenv("LEAFEN_CONTAINER_RUNTIME", "1")
			t.Setenv("LEAFEN_PUBLISHED_PORT", strconv.Itoa(w.port))
			w.agentConnectsAfterYes(t)
		}},
		{"PageThroughAPI", w.pageThroughAPI},
		{"PageTextThroughAPI", w.pageTextThroughAPI},
		{"DatabaseThroughAPI", w.databaseThroughAPI},
	}
	for _, step := range steps {
		if !t.Run(step.name, step.run) {
			t.Fatalf("making the folder stopped at %s", step.name)
		}
	}
	w.server.stop()
	start := startLine(t, w.server)
	if !start.fresh {
		t.Fatalf("the published program didn't start on a new data folder: %s", start.text)
	}
	madeAt := time.Now().UTC()
	folder := publishedFolder{
		Version: start.version(), Build: start.build, Schema: start.schema, MadeFrom: madeFrom,
		MadeAt: madeAt.Format(time.DateOnly), WorkspaceID: w.workspaceID, PageID: w.pageID,
		DataSourceID: w.sourceID, TitlePropertyID: w.titleID, AgentKey: w.key,
		// A day short of the year, so a clock a little ahead never uses an ended key.
		KeyEndsAt: madeAt.AddDate(1, 0, -1).Format(time.DateOnly),
	}
	out := filepath.Join("testdata", "published", folder.Version)
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := packFolder(w.dataDir(), filepath.Join(out, "data.tar.gz")); err != nil {
		t.Fatal(err)
	}
	raw, err := json.MarshalIndent(folder, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "made.json"), append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("made %s (build %s, data schema %d)", out, folder.Build, folder.Schema)
}

// packFolder writes the folder's files and folders into a gzipped tar, by
// their paths inside it, with no owner's name or number.
func packFolder(dir, archive string) error {
	file, err := os.Create(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	zipped := gzip.NewWriter(file)
	packed := tar.NewWriter(zipped)
	err = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == dir {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() && !info.IsDir() {
			return nil
		}
		name, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(name)
		if info.IsDir() {
			header.Name += "/"
		}
		header.Uid, header.Gid, header.Uname, header.Gname = 0, 0, "", ""
		header.Format = tar.FormatPAX
		header.AccessTime, header.ChangeTime = time.Time{}, time.Time{}
		if err := packed.WriteHeader(header); err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		source, err := os.Open(path)
		if err != nil {
			return err
		}
		defer source.Close()
		_, err = io.Copy(packed, source)
		return err
	})
	if err != nil {
		return err
	}
	if err := packed.Close(); err != nil {
		return err
	}
	if err := zipped.Close(); err != nil {
		return err
	}
	return file.Close()
}

// unpackFolder puts a folder packFolder wrote into dir.
func unpackFolder(archive, dir string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	zipped, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	packed := tar.NewReader(zipped)
	for {
		header, err := packed.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.FromSlash(strings.TrimSuffix(header.Name, "/"))
		if !filepath.IsLocal(name) {
			return &fs.PathError{Op: "unpack", Path: header.Name, Err: fs.ErrInvalid}
		}
		path := filepath.Join(dir, name)
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(path, 0o700); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				return err
			}
			out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, header.FileInfo().Mode().Perm()|0o600)
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, packed); err != nil {
				out.Close()
				return err
			}
			if err := out.Close(); err != nil {
				return err
			}
		default:
			return &fs.PathError{Op: "unpack", Path: header.Name, Err: fs.ErrInvalid}
		}
	}
}

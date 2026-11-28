//go:build !leafen_noapps

package app

import (
	"bytes"
	"io/fs"
	"slices"
	"strings"
	"time"

	appsdk "leafen.org/leafen/sdk/app"
)

// A built-in app's screen reaches Leafen through ui/leafen-app-sdk.js, the
// app SDK's screen module, as an app `leafen app init` makes does. The
// executable keeps that module once (sdk/app/dist/index.js) rather than a
// copy in each app's folder, and every shipped built-in app with a ui/
// folder holds it at that path in its package: the same bytes the folders
// once kept, so the same package hash. A folder that keeps a file there
// keeps its own.
const appBuiltinSDKFile = "leafen-app-sdk.js"

// appBuiltinSourceWithSDK is source with the app SDK's module in each app's
// ui/ folder.
func appBuiltinSourceWithSDK(source fs.FS) fs.FS {
	module, err := fs.ReadFile(appsdk.Files, "dist/index.js")
	if err != nil {
		panic(err)
	}
	return appBuiltinSDKSource{source: source, module: module}
}

type appBuiltinSDKSource struct {
	source fs.FS
	module []byte
}

// screenFolder says whether name is an app's ui/ folder, "<app>/ui".
func (s appBuiltinSDKSource) screenFolder(name string) bool {
	app, rest, ok := strings.Cut(name, "/")
	if !ok || rest != "ui" || app == "" || app == "." {
		return false
	}
	info, err := fs.Stat(s.source, name)
	return err == nil && info.IsDir()
}

// added says whether name is the module this source adds: not in the folder.
func (s appBuiltinSDKSource) added(name string) bool {
	folder, file, ok := strings.Cut(name, "/ui/")
	if !ok || file != appBuiltinSDKFile || !s.screenFolder(folder+"/ui") {
		return false
	}
	_, err := fs.Stat(s.source, name)
	return err != nil
}

func (s appBuiltinSDKSource) Open(name string) (fs.File, error) {
	if s.added(name) {
		return &appBuiltinSDKOpen{Reader: bytes.NewReader(s.module), info: appBuiltinSDKInfo{size: int64(len(s.module))}}, nil
	}
	return s.source.Open(name)
}

func (s appBuiltinSDKSource) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(s.source, name)
	if err != nil || !s.added(name+"/"+appBuiltinSDKFile) {
		return entries, err
	}
	entries = append(entries, fs.FileInfoToDirEntry(appBuiltinSDKInfo{size: int64(len(s.module))}))
	slices.SortFunc(entries, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return entries, nil
}

func (s appBuiltinSDKSource) Stat(name string) (fs.FileInfo, error) {
	if s.added(name) {
		return appBuiltinSDKInfo{size: int64(len(s.module))}, nil
	}
	return fs.Stat(s.source, name)
}

type appBuiltinSDKOpen struct {
	*bytes.Reader
	info appBuiltinSDKInfo
}

func (f *appBuiltinSDKOpen) Stat() (fs.FileInfo, error) { return f.info, nil }
func (f *appBuiltinSDKOpen) Close() error               { return nil }

type appBuiltinSDKInfo struct{ size int64 }

func (i appBuiltinSDKInfo) Name() string       { return appBuiltinSDKFile }
func (i appBuiltinSDKInfo) Size() int64        { return i.size }
func (i appBuiltinSDKInfo) Mode() fs.FileMode  { return 0o444 }
func (i appBuiltinSDKInfo) ModTime() time.Time { return time.Time{} }
func (i appBuiltinSDKInfo) IsDir() bool        { return false }
func (i appBuiltinSDKInfo) Sys() any           { return nil }

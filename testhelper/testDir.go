package testhelper

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	dirMapDfltDirPerms  = 0o750
	dirMapDfltFilePerms = 0o600
)

// DirMapEntry records the actual filename and expected content of a
// generated file. It is also used as the template value when making the test
// data directory.
type DirMapEntry struct {
	Filename   string
	Exists     bool
	IsDir      bool
	HasContent bool
	Content    string
	Perms      os.FileMode
}

// DirMap records a mapping between token names and entries in a generated
// test directory.
//
// You should create a template map and then call [DirMap.MakeTestDataDir] to
// generate the data directory and return a final map which will have been
// validated and the Filenames prefixed with the path to the containing
// directory. The template map should only be used once and not at all after
// [DirMap.MakeTestDataDir] has been called on it.
type DirMap map[string]DirMapEntry

// MakeTestDataDir constructs the test directory from the supplied DirMap and
// returns a DirMap and a cleanup function. The cleanup function must be
// called if it is non-nil (typically in a defer statement). The returned
// DirMap will be nil if any problems were encountered when creating the test
// directory. The test directory will be a subdirectory of the testdata
// directory in the directory being tested with a name derived from the test
// name as given by the t.Name() function. The testdata directory will be
// created if necessary. Only the returned DirMap should be used.
func (dm DirMap) MakeTestDataDir(t TI) (DirMap, func()) {
	t.Helper()

	baseDir := filepath.Join("testdata", "tmpDir."+t.Name())

	dm = dm.checkMap(t, baseDir)
	if dm == nil {
		return nil, nil
	}

	if err := dm.makeBaseDirForTests(baseDir); err != nil {
		t.Log(t.Name())
		t.Fatalf("couldn't create the test directory: %s", err)

		return nil, nil
	}

	cleanup := func() { _ = os.RemoveAll(baseDir) }

	if !dm.makeDirs(t) {
		return nil, cleanup
	}

	if !dm.makeFiles(t) {
		return nil, cleanup
	}

	if !dm.applyPerms(t) {
		return nil, cleanup
	}

	return dm, cleanup
}

// makeBaseDirForTests creates the base directory for the tests. It will also
// create the testdata directory if it doesn't already exist. Unexpected
// errors are returned.
func (dm DirMap) makeBaseDirForTests(baseDir string) error {
	if err := os.Mkdir("testdata", dirMapDfltDirPerms); err != nil &&
		!errors.Is(err, fs.ErrExist) {
		return err
	}

	return os.Mkdir(baseDir, dirMapDfltDirPerms)
}

// checkMap checks and cleans the DirMap. The new, cleaned DirMap is returned
// if there were no problems, otherwise a nil map is returned. The new map
// will have every filename prefixed with the base directory name. The
// supplied map should not be used after this call and will have had all
// entries deleted.
func (dm DirMap) checkMap(t TI, baseName string) DirMap {
	t.Helper()

	cleanMap := DirMap{}

	dupDetector := map[string]string{}

	dmKeys := slices.Sorted(maps.Keys(dm)) // sorted to make tests reproducible

	for _, k := range dmKeys {
		dme := dm[k]

		if dme.Filename == "" {
			t.Log(t.Name())
			t.Log("\t: ", k)
			t.Fatal("\t: the Filename is empty")

			return nil
		}

		newFileName := filepath.Join(baseName, dme.Filename)

		if otherKey, seenBefore := dupDetector[newFileName]; seenBefore {
			t.Log(t.Name())
			t.Logf("\t: map entries %q and %q both have filename: %q",
				otherKey, k, newFileName)
			t.Fatal("\t: duplicate filename")

			return nil
		}

		dupDetector[newFileName] = k

		if !strings.HasPrefix(newFileName, baseName) {
			t.Log(t.Name())
			t.Log("\t: ", k)
			t.Logf("\t:      filename: %q", dme.Filename)
			t.Logf("\t:   joined name: %q", newFileName)
			t.Logf("\t: doesn't start: %q", baseName)
			t.Fatal("\t: bad filename")

			return nil
		}

		if perms := dme.Perms & fs.ModePerm; perms != dme.Perms {
			t.Log(t.Name())
			t.Log("\t: ", k)
			t.Logf("\t:  perms: %11.11O != %11.11O", dme.Perms, perms)
			t.Logf("\t: extras: %11.11O", dme.Perms&(^fs.ModePerm))
			t.Fatal("\t: mode bits are not all permissions")

			return nil
		}

		if problem := dme.contentProblems(); problem != "" {
			t.Log(t.Name())
			t.Log("\t: ", k)
			t.Fatal("\t: ", problem)

			return nil
		}

		dme.Filename = newFileName
		cleanMap[k] = dme
		delete(dm, k)
	}

	return cleanMap
}

// contentProblems returns a non-empty problem string if the entry has an
// invalid content.
func (dme DirMapEntry) contentProblems() string {
	if dme.HasContent {
		if !dme.Exists {
			return "content has been given for a non-existent file"
		}

		if dme.IsDir {
			return "content has been given for a directory"
		}

		if dme.Content == "" {
			return "no content provided"
		}

		return ""
	}

	if dme.Content != "" {
		return "content provided but HasContent is not set"
	}

	return ""
}

// makeDirs creates the directories in the DirMap. It will log any problems
// in the test log. If all the directories were successfully created it will
// return true, otherwise false.
func (dm DirMap) makeDirs(t TI) bool {
	t.Helper()

	for k, dme := range dm {
		if !dme.Exists {
			continue
		}

		if !dme.IsDir {
			continue
		}

		if err := os.Mkdir(dme.Filename, dirMapDfltDirPerms); err != nil {
			t.Log(t.Name())
			t.Log(k)
			t.Fatalf("couldn't Mkdir %q: %s", dme.Filename, err)

			return false
		}
	}

	return true
}

// makeFiles creates the files in the DirMap. It will log any problems
// in the test log. If all the files were successfully created it will
// return true, otherwise false.
func (dm DirMap) makeFiles(t TI) bool {
	t.Helper()

	for k, dme := range dm {
		if !dme.Exists {
			continue
		}

		if dme.IsDir {
			continue
		}

		f, err := os.OpenFile(dme.Filename,
			os.O_RDWR|os.O_CREATE,
			dirMapDfltFilePerms)
		if err != nil {
			t.Log(t.Name())
			t.Log(k)
			t.Fatalf("couldn't create %q: %s", dme.Filename, err)
		}

		if dme.HasContent {
			if _, err := f.WriteString(dme.Content); err != nil {
				f.Close()

				t.Log(t.Name())
				t.Log(k)
				t.Fatalf("couldn't populate %q: %s", dme.Filename, err)
			}
		}

		f.Close()
	}

	return true
}

// applyPerms applies the desired permissions to the entries in the
// DirMap. It will log any problems in the test log. If all permissions were
// successfully applied it will return true, otherwise false.
func (dm DirMap) applyPerms(t TI) bool {
	t.Helper()

	for k, dme := range dm {
		if !dme.Exists {
			continue
		}

		if err := os.Chmod(dme.Filename, dme.Perms); err != nil {
			t.Log(t.Name())
			t.Log(k)
			t.Fatalf("couldn't Chmod %q: %s", dme.Filename, err)

			return false
		}
	}

	return true
}

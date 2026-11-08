package testhelper

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// MakeTempDir creates a directory with the given name and permissions and
// returns a function that will delete the directory. This can be used as a
// defer func to tidy up after the tests are complete. This might be useful
// where you want to create an empty or unreadable directory for a test.
//
// It will panic if the directory cannot be created or the permissions set.
//
// Only the Permission bits of the perms are used, any other values are
// masked out before use.
func MakeTempDir(name string, perms os.FileMode) func() {
	cleanup, err := makeDirWithPerms(name, perms)
	if err != nil {
		panic(err)
	}

	return cleanup
}

// makeDirWithPerms creates a directory with the given name and
// permissions. It returns a cleanup function and any error detected during
// the operation. If err is non-nil the directory will not exist.
func makeDirWithPerms(name string, perms os.FileMode) (func(), error) {
	if err := os.Mkdir(name, perms&os.ModePerm); err != nil {
		return func() {}, err
	}

	// Mkdir applies umask so this forces the desired permissions
	if err := os.Chmod(name, perms&os.ModePerm); err != nil {
		_ = os.Remove(name)

		return func() {}, err
	}

	return func() { _ = os.Remove(name) }, nil
}

// TempChmod will change the FileMode of the named file and return a function
// that will restore the original perms.
//
// It will panic if the permission bits can't be set or the original values
// obtained.
//
// Only the Permission bits of the perms are used, any other values are
// masked out before use.
func TempChmod(name string, perms os.FileMode) func() {
	fi, err := os.Stat(name)
	if err != nil {
		panic(err)
	}

	err = os.Chmod(name, perms&os.ModePerm)
	if err != nil {
		panic(err)
	}

	return func() { _ = os.Chmod(name, fi.Mode()&os.ModePerm) }
}

// MakeTempDirCopy creates a temporary directory and copies the contents of
// fromDir into it. It returns the name of the temporary directory, a
// function to clean up (remove the temp dir) and any error encountered.
// Only regular files and sub-directories can be copied. Any other
// types of file in the from-directory will cause an error.
func MakeTempDirCopy(fromDir string) (string, func() error, error) {
	tmpDir, err := os.MkdirTemp("", "testdir.")
	if err != nil {
		return "", func() error { return nil }, err
	}

	err = copyDirFromTo(fromDir, tmpDir)

	return tmpDir, func() error { return os.RemoveAll(tmpDir) }, err
}

// copyDirFromTo copies the contents of "from" into "to". It will call itself
// recursively for subdirectories and return the first error encountered.
// Both "from" and "to" directories should exist before it is called.
//
// This differs from the os.CopyFS in that it preserves permissions and only
// copies directories and regular files.
func copyDirFromTo(from, to string) error { //nolint:cyclop
	d, cleanup, err := openDirectory(from)

	defer cleanup()

	if err != nil {
		return err
	}

	for {
		fiList, err := d.Readdir(1)
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return err
		}

		if len(fiList) == 0 {
			return errors.New("no FileInfo returned from Readdir")
		}

		fi := fiList[0]

		if fi.IsDir() {
			var (
				newFromDir = filepath.Join(from, fi.Name())
				newToDir   = filepath.Join(to, fi.Name())
			)

			_, err = makeDirWithPerms(newToDir, fi.Mode()&fs.ModePerm)
			if err != nil {
				return err
			}

			err = copyDirFromTo(newFromDir, newToDir)
			if err != nil {
				return err
			}
		} else if fi.Mode().IsRegular() {
			var (
				fromFile = filepath.Join(from, fi.Name())
				toFile   = filepath.Join(to, fi.Name())
			)

			fromBytes, err := os.ReadFile(fromFile) //nolint:gosec
			if err != nil {
				return err
			}

			err = os.WriteFile(toFile, //nolint:gosec
				fromBytes,
				fi.Mode()&fs.ModePerm)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf(
				"only directories & regular files can be copied, %q is neither",
				filepath.Join(from, fi.Name()))
		}
	}

	return nil
}

// openDirectory opens the supplied directory name and confirms that it is
// indeed a directory. It returns the open File, any errors and a cleanup
// function that should be called when the directory is no longer needed.
func openDirectory(dirname string) (*os.File, func(), error) {
	d, err := os.Open(dirname) //nolint:gosec
	if err != nil {
		return nil, func() {}, err
	}

	fi, err := d.Stat()
	if err != nil {
		d.Close()

		return nil, func() {}, err
	}

	if !fi.IsDir() {
		d.Close()

		return nil, func() {}, errors.New(dirname + " is not a directory")
	}

	return d, func() { d.Close() }, nil
}

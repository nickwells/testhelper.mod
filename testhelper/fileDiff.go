package testhelper

import "io/fs"

// fileKind is the kind of difference that has been detected
type fileDiffKind int

const (
	noDiff fileDiffKind = iota
	openErr
	readDirErr
	statErr
	modeDiff
	permDiff
	fileTypeDiff
	badFileType
	entryMissing
	sizeDiff
	contentsDiff
	maxKind // a sentinel value - do not use. Add new consts above
)

// fileDiff records the details of a difference detected. Different fields
// are filled in for the various difference kinds.
type fileDiff struct {
	// names
	act string
	exp string

	err error

	actMode fs.FileMode
	expMode fs.FileMode

	actSize int64
	expSize int64

	// extraInfo is only populated for certain difference kinds
	extraInfo string

	kind fileDiffKind
}

// hasValidKind returns true if the fileDiff.kind value is valid, false
// otherwise.
func (fd fileDiff) hasValidKind() bool {
	if fd.kind < noDiff {
		return false
	}

	if fd.kind >= maxKind {
		return false
	}

	return true
}

// setActName sets the act name field in the fileDiff
func setActName(fd *fileDiff, name string) {
	fd.act = name
}

// setExpName sets the exp name field in the fileDiff
func setExpName(fd *fileDiff, name string) {
	fd.exp = name
}

// nameSetter is the type of a function used to set the name of an object in
// the fileDiff. Note that both setActName and setExpName mathch this
// function type.
type nameSetter func(*fileDiff, string)

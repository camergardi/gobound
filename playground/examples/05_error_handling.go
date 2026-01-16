package examples

// Error Handling Patterns
//
// This example shows how gobound tracks error handling patterns
// and conditional return values.

import "errors"

var ErrNotFound = errors.New("not found")

type File struct {
	data []byte
}

// returns: file != nil (when err == nil)
func OpenFile(path string) (*File, error) {
	if path == "" {
		return nil, ErrNotFound // want "return violates constraint: file != nil"
	}
	return &File{data: []byte("content")}, nil
}

// requires: f != nil
func ReadFile(f *File) []byte {
	return f.data
}

// requires: f != nil
func CloseFile(f *File) {}

// ==== STANDARD ERROR HANDLING ====

func StandardErrorHandling(path string) ([]byte, error) {
	f, err := OpenFile(path)
	if err != nil {
		return nil, err
	}
	// f != nil is established from error check
	return ReadFile(f), nil
}

// ==== MISSING ERROR CHECK ====

func MissingErrorCheck(path string) []byte {
	f, _ := OpenFile(path)
	// Ignored error - f may be nil
	return ReadFile(f) // want "cannot prove constraint: f != nil"
}

// ==== DEFERRED CLOSE ====

func DeferredClose(path string) ([]byte, error) {
	f, err := OpenFile(path)
	if err != nil {
		return nil, err
	}
	defer CloseFile(f) // OK: f != nil established
	return ReadFile(f), nil
}

// ==== ERROR CHECK IN NESTED SCOPE ====
// Even with complex control flow, gobound tracks the facts correctly

func ErrorCheckNestedScope(path string) []byte {
	var f *File
	var err error
	if path != "" {
		f, err = OpenFile(path)
		if err != nil {
			return nil
		}
		// f != nil is established here after error check
		return ReadFile(f) // OK
	}
	// path was "", f is still nil
	return nil
}

// ==== MULTIPLE RESOURCES ====

func MultipleResources(path1, path2 string) ([]byte, error) {
	f1, err := OpenFile(path1)
	if err != nil {
		return nil, err
	}
	// f1 != nil

	f2, err := OpenFile(path2)
	if err != nil {
		CloseFile(f1) // OK
		return nil, err
	}
	// Both f1 and f2 are != nil
	defer CloseFile(f1)
	defer CloseFile(f2)
	return append(ReadFile(f1), ReadFile(f2)...), nil
}

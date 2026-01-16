package examples

// Error Handling Patterns
//
// Go's error handling creates implicit nil/non-nil relationships.
// This example shows common patterns and their constraint implications.

import (
	"errors"
	"io"
)

type File struct {
	Name string
}

type Reader interface {
	Read([]byte) (int, error)
}

// returns: file != nil (when err == nil)
func OpenFile(path string) (*File, error) {
	if path == "" {
		return nil, errors.New("empty path")
	}
	return &File{Name: path}, nil
}

// requires: f != nil
func ReadFile(f *File) ([]byte, error) {
	return nil, nil
}

// requires: f != nil
func CloseFile(f *File) error {
	return nil
}

// PATTERN 1: Standard error check
func StandardErrorCheck(path string) error {
	f, err := OpenFile(path)
	if err != nil {
		return err
	}
	defer CloseFile(f) // OK: f != nil after error check

	_, err = ReadFile(f) // OK: f != nil
	return err
}

// PATTERN 2: Error check with else (anti-pattern)
func ErrorCheckWithElse(path string) ([]byte, error) {
	f, err := OpenFile(path)
	if err != nil {
		return nil, err
	} else {
		// In else branch, err == nil, so f != nil
		return ReadFile(f) // OK
	}
}

// PATTERN 3: Deferred error assignment
func DeferredError(path string) (data []byte, err error) {
	f, err := OpenFile(path)
	if err != nil {
		return nil, err
	}

	defer func() {
		closeErr := CloseFile(f) // OK: f != nil
		if err == nil {
			err = closeErr
		}
	}()

	return ReadFile(f) // OK: f != nil
}

// PATTERN 4: Multiple sequential errors
func SequentialErrors(path1, path2 string) error {
	f1, err := OpenFile(path1)
	if err != nil {
		return err
	}
	// f1 != nil

	f2, err := OpenFile(path2)
	if err != nil {
		CloseFile(f1) // OK: f1 != nil from earlier
		return err
	}
	// f2 != nil

	defer CloseFile(f1) // OK
	defer CloseFile(f2) // OK

	_, err = ReadFile(f1) // OK
	if err != nil {
		return err
	}

	_, err = ReadFile(f2) // OK
	return err
}

// ANTI-PATTERN 1: Forgetting error check
func ForgotErrorCheck(path string) []byte {
	f, _ := OpenFile(path) // Ignores error!
	data, _ := ReadFile(f) // want "cannot prove: f != nil"
	return data
}

// ANTI-PATTERN 2: Checking wrong variable
func CheckWrongVariable(path string) error {
	f, openErr := OpenFile(path)
	otherErr := doSomething()
	if otherErr != nil { // Wrong! Should check openErr
		return otherErr
	}
	_ = openErr // openErr is never checked!
	return CloseFile(f) // want "cannot prove: f != nil"
}

// ANTI-PATTERN 3: Error shadowing
func ErrorShadowing(path string) error {
	f, err := OpenFile(path)
	if err != nil {
		return err
	}
	// f != nil here

	// Shadowing creates new err variable
	if data, err := ReadFile(f); err != nil {
		_ = data
		return err
	}

	// Original err is still nil, f still valid
	return CloseFile(f) // OK: f != nil (original scope)
}

// PATTERN 5: io.EOF is not always an error
func HandleEOF(r Reader) ([]byte, error) {
	buf := make([]byte, 1024)
	n, err := r.Read(buf)

	if err != nil && err != io.EOF {
		return nil, err
	}

	// err is either nil or EOF - both are "success" cases
	// But n could be 0
	if n == 0 {
		return nil, nil
	}

	return buf[:n], nil
}

func doSomething() error { return nil }

package report

import (
	"encoding/json"

	"github.com/gobound/gobound/pkg/types"
)

// jsonDiagnostic is the JSON representation of a diagnostic.
type jsonDiagnostic struct {
	File       string         `json:"file"`
	Line       int            `json:"line"`
	Column     int            `json:"column"`
	Level      string         `json:"level"`
	Message    string         `json:"message"`
	Constraint jsonConstraint `json:"constraint"`
	FuncName   string         `json:"func_name,omitempty"`
	CallExpr   string         `json:"call_expr,omitempty"`
}

// jsonConstraint is the JSON representation of a constraint.
type jsonConstraint struct {
	Raw  string `json:"raw"`
	Kind string `json:"kind"`
}

// FormatJSON formats diagnostics as JSON.
// Returns a JSON array of diagnostics.
// Empty array [] for no diagnostics.
// Output is a single line (not pretty-printed).
//
// returns: data != nil (when err == nil)
func FormatJSON(diagnostics []types.Diagnostic) ([]byte, error) {
	if len(diagnostics) == 0 {
		return []byte("[]"), nil
	}

	jsonDiags := make([]jsonDiagnostic, len(diagnostics))
	for i, d := range diagnostics {
		jsonDiags[i] = jsonDiagnostic{
			File:    d.File,
			Line:    d.Line,
			Column:  d.Column,
			Level:   d.Level,
			Message: d.Message,
			Constraint: jsonConstraint{
				Raw:  d.Constraint.Raw,
				Kind: d.Constraint.Kind,
			},
			FuncName: d.FuncName,
			CallExpr: d.CallExpr,
		}
	}

	return json.Marshal(jsonDiags)
}

package mcp

import (
	"fmt"
	"strings"

	"github.com/qist/tervion/internal/operation"
)

// Grade and Operation alias the shared Operation Catalog so mcp code and
// tests use one source of truth with the panel-side authorization middleware.
type Grade = operation.Grade

const (
	GradeRead = operation.GradeRead
	GradeA    = operation.GradeA
	GradeB    = operation.GradeB
	GradeC    = operation.GradeC
)

type Operation = operation.Operation

var readOperations = operation.ReadOperations()

// mustOperation returns the catalog entry for id or fails fast at startup.
func mustOperation(id string) Operation {
	op, ok := operation.ByID(id)
	if !ok {
		panic("mcp: operation not registered in catalog: " + id)
	}
	return op
}

// ValidateCatalog enforces the catalog invariants; called by NewServer so any
// drift between read tools, generic allowlist, and risk grades fails fast.
func ValidateCatalog() error {
	return operation.Validate()
}

// expandOperationPath expands the single path template of a read operation,
// substituting ":id" with id (which must be positive).
func expandOperationPath(id string, objID int64) (string, error) {
	op := mustOperation(id)
	if op.Grade != GradeRead || len(op.Paths) != 1 || !strings.Contains(op.Paths[0], ":id") {
		return "", fmt.Errorf("operation %q does not take an object ID", id)
	}
	return operation.ExpandPath(op, objID)
}

// operationPath returns the single static path template of a read operation.
func operationPath(id string) string {
	op := mustOperation(id)
	if op.Grade != GradeRead || len(op.Paths) != 1 || strings.Contains(op.Paths[0], ":id") {
		panic("mcp: operation does not have a single static path: " + id)
	}
	return op.Paths[0]
}

// operationPaths returns all path templates of a composite read operation.
func operationPaths(id string) []string {
	op := mustOperation(id)
	if op.Grade != GradeRead || len(op.Paths) == 0 {
		panic("mcp: operation has no catalog paths: " + id)
	}
	return op.Paths
}

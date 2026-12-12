// Package constants provides shared build-time constants for TERVION binaries.
//
// Version is the single source of truth for the program version, used by both
// the Panel (cmd/tervion) and the Agent (cmd/agent).
//
// Resolution order:
//  1. -ldflags override: go build -ldflags "-X github.com/qist/tervion/internal/constants.Version=v2.0" .
//  2. Embedded version file (internal/constants/version)
package constants

import (
	_ "embed"
	"strings"
)

//go:embed version
var versionFile string

// Version holds the program version. It can be overridden at build time via
// -ldflags:
//
//	go build -ldflags "-X github.com/qist/tervion/internal/constants.Version=v2.0" ./cmd/tervion
//	go build -ldflags "-X github.com/qist/tervion/internal/constants.Version=v2.0" ./cmd/agent
var Version = ""

// AgentPQALPN is advertised by Agent TLS clients that hold an ML-DSA-65
// certificate and trust the post-quantum CA. The panel gRPC server uses it to
// select the ML-DSA server certificate; Agents without it stay on ECDSA.
const AgentPQALPN = "tervion-mtls-pq"

func init() {
	if Version == "" {
		Version = strings.TrimSpace(versionFile)
	}
}

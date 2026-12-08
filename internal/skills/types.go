// Package skills owns the single weeco install, the canonical skill source and
// the per-agent skill links. It is pure Go and does not depend on the desktop
// shell.
package skills

import (
	"errors"
	"fmt"
	"strings"
)

// AgentID identifies an agent whose skill directory weeco can link.
type AgentID string

const (
	AgentClaude AgentID = "claude"
	AgentCodex  AgentID = "codex"
	AgentPi     AgentID = "pi"
	AgentOMP    AgentID = "omp"
)

// AgentIDs returns the supported agents in stable display order.
func AgentIDs() []AgentID {
	return []AgentID{AgentClaude, AgentCodex, AgentPi, AgentOMP}
}

// ParseAgent validates and normalises an agent name.
func ParseAgent(name string) (AgentID, error) {
	agent := AgentID(strings.ToLower(strings.TrimSpace(name)))
	if agent.Valid() {
		return agent, nil
	}
	return "", fmt.Errorf("unknown agent %q: want claude, codex, pi or omp", name)
}

// Valid reports whether the agent is one of the four supported agents.
func (a AgentID) Valid() bool {
	switch a {
	case AgentClaude, AgentCodex, AgentPi, AgentOMP:
		return true
	}
	return false
}

// State describes the relation between an agent skill path and the canonical
// skill source.
type State string

const (
	StateUnlinked      State = "unlinked"
	StateLinked        State = "linked"
	StateBroken        State = "broken"
	StateForeign       State = "foreign"
	StateConflict      State = "conflict"
	StateCopy          State = "copy"
	StateSourceMissing State = "source_missing"
	StateSourceStale   State = "source_stale"
)

// Status is the observed state of one agent's weeco skill path.
type Status struct {
	Agent     AgentID `json:"agent"`
	State     State   `json:"state"`
	Path      string  `json:"path"`
	Target    string  `json:"target,omitempty"`
	Canonical string  `json:"canonical"`
	Managed   bool    `json:"managed"`
	Detail    string  `json:"detail,omitempty"`
}

var (
	// ErrConflict reports an existing path weeco must not replace without an
	// explicit backup.
	ErrConflict = errors.New("skill path conflict")
	// ErrSourceMissing reports that no usable canonical skill source exists.
	ErrSourceMissing = errors.New("skill source missing")
	// ErrSourceStale reports that the canonical source does not match its
	// install metadata.
	ErrSourceStale = errors.New("skill source is stale")
)

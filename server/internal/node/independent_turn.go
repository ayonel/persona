package node

import "github.com/nwverse/persona/server/internal/proto"

type observedTurns map[string]int

func independentTurns(list []proto.Session) observedTurns {
	var ids observedTurns
	for i := range list {
		s := &list[i]
		if s.Capabilities != nil && s.Capabilities.IndependentTurn && s.Status == proto.StatusWorking &&
			!s.StartedByPersona && !s.Assistant && s.SessionID != "" {
			if ids == nil {
				ids = make(observedTurns)
			}
			ids[s.SessionID] = 0
		}
	}
	// Never let a duplicate id transfer evidence to a different row.
	if len(ids) > 0 {
		for i := range list {
			id := list[i].SessionID
			if _, ok := ids[id]; ok {
				ids[id]++
			}
		}
	}
	return ids
}

func (ids observedTurns) apply(rows []proto.Session) {
	for i := range rows {
		s := &rows[i]
		if ids[s.SessionID] == 1 && s.Capabilities != nil && s.Status == proto.StatusWorking && !s.StartedByPersona && !s.Assistant {
			caps := *s.Capabilities
			caps.IndependentTurn = true
			s.Capabilities = &caps
		}
	}
}

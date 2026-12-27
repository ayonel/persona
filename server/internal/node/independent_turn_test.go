package node

import (
	"testing"

	"github.com/nwverse/persona/server/internal/proto"
)

func TestIndependentTurnStillRequiresNativeProbe(t *testing.T) {
	c := newPipeRuntimeConn(t, nil)
	c.ready, c.sessionsListed = true, true
	c.sessions = []proto.Session{{SessionID: "external", SourceKind: proto.SourceRuntime, SourceInstanceID: "observer",
		Status: proto.StatusWorking, Capabilities: &proto.SessionCapabilities{IndependentTurn: true}}}
	b := &runtimeRegistry{conns: map[int]*runtimeConn{1: c}}
	if b.switchPeers() != nil {
		t.Fatal("missing native probe accepted")
	}
	c.hello.Caps.CheckIdle = true
	if peers := b.switchPeers(); len(peers) != 1 || peers[c] != c.peer {
		t.Fatal("expected live authority to be probed")
	}
	c.sessions[0].StartedByPersona = true
	if b.switchPeers() != nil {
		t.Fatal("owned work was ignored")
	}
}

func TestIndependentTurnNormalization(t *testing.T) {
	h := &runtimeConn{hello: runtimeHello{Runtime: "observer", Agent: "observer"}}
	a := proto.Session{SessionID: "external", Status: proto.StatusWorking, Capabilities: &proto.SessionCapabilities{IndependentTurn: true}}
	b := proto.Session{SessionID: "owned", Status: proto.StatusWorking}
	check := func(want bool) {
		t.Helper()
		rows := normalizeRuntimeSessions(h, []proto.Session{a, b})
		if len(rows) != 2 || proto.IndependentRuntimeTurn(rows[0]) != want || proto.IndependentRuntimeTurn(rows[1]) {
			t.Fatal("unexpected evidence after normalization")
		}
	}
	check(false)
	h.hello.Caps.CheckIdle = true
	check(true)
	h.hello.Caps.RemoteAgent = true
	check(false)
	h.hello.Caps.RemoteAgent = false
	b.SessionID = a.SessionID
	if rows := normalizeRuntimeSessions(h, []proto.Session{b, a}); len(rows) != 1 || proto.IndependentRuntimeTurn(rows[0]) {
		t.Fatal("a duplicate lent its evidence to another turn")
	}
}

package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/session"
)

func TestEntryCrowdWaitsForInitialRemotePlayersOnly(t *testing.T) {
	state := game.New()
	a := &App{state: state, world: &session.World{Packets: make(chan []byte)},
		wv: &worldView{actors: make(map[uint32]*remoteActor)}}
	if ready, _ := a.entryPlayerProgress(); ready {
		t.Fatal("entry finished before the server sent the initial view")
	}
	for id := uint32(1); id <= 300; id++ {
		state.Entities[id] = &game.Entity{ID: id, Kind: game.KindUser, Shape: &proto.UserShape{ID: id}}
	}
	a.captureEntryPlayers()
	for id := uint32(1); id < 299; id++ {
		e := state.Entities[id]
		a.wv.actors[id] = &remoteActor{entity: e, shape: *e.Shape}
	}
	if ready, progress := a.entryPlayerProgress(); ready || progress <= .9 || progress >= 1 {
		t.Fatalf("entry reported ready with players still queued: %t, %f", ready, progress)
	}
	// A late arrival, including a replacement of the same ID, uses the
	// ordinary reveal budget once the loading screen closes.
	state.Entities[299] = &game.Entity{ID: 299, Kind: game.KindUser, Shape: &proto.UserShape{ID: 299}}
	delete(state.Entities, 300)
	state.Entities[301] = &game.Entity{ID: 301, Kind: game.KindUser, Shape: &proto.UserShape{ID: 301}}
	if ready, progress := a.entryPlayerProgress(); !ready || progress != 1 {
		t.Fatalf("late arrivals or departed players blocked entry: %t, %f", ready, progress)
	}
}

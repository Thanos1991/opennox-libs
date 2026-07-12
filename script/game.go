package script

import (
	"context"
	"image"
	"time"

	"github.com/opennox/libs/types"
)

var global Game = BaseGame{}

// Runtime returns a global runtime instance.
func Runtime() Game {
	return global
}

type gameKey struct{}

// WithGame stores Game reference in the context.
func WithGame(ctx context.Context, g Game) context.Context {
	return context.WithValue(ctx, gameKey{}, g)
}

// GetGame loads Game from the context.
func GetGame(ctx context.Context) Game {
	return ctx.Value(gameKey{}).(Game)
}

// MapSwitcher is an optional Game capability: switching to a different map.
// Implementations that support it allow scripts to build multi-map worlds.
type MapSwitcher interface {
	// SwitchMap ends the current map and loads the named one,
	// preserving player characters (campaign-style transition).
	SwitchMap(name string)
}

// SpellTeacher is an optional Game capability: spawning spell-reward books
// that permanently teach a spell to the picking player (of a compatible
// class). Used by the open-world academy to build spell classrooms.
type SpellTeacher interface {
	// GiveSpellBook spawns a spell-reward book at (x, y). On pickup it teaches
	// the named spell (e.g. "SPELL_MAGIC_MISSILE"). Returns false if the spell
	// name is unknown.
	GiveSpellBook(x, y float32, spell string) bool
}

// Factions is an optional Game capability for team-based friend/foe control.
// The open-world layer uses it to make a player's own class faction friendly
// while other factions stay hostile: units are enemies unless they share a
// team, so placing the host player and same-faction units on one named team
// pacifies them.
type Factions interface {
	// HostPlayerClass returns the host player's class ("warrior", "wizard",
	// "conjurer") or "" if unknown.
	HostPlayerClass() string
	// SetHostPlayerTeam puts the host player on the named team, creating it if
	// needed. An empty name is a no-op.
	SetHostPlayerTeam(name string)
	// SetAllUnitsTeam puts every monster/NPC currently on the map on the named
	// team (players are not affected). An empty name is a no-op.
	SetAllUnitsTeam(name string)
}

type Game interface {
	TimeSource

	// BlindPlayers blinds or unblinds all players.
	BlindPlayers(blind bool)
	// CinemaPlayers enables a wide-screen "cinema" mode for all players.
	CinemaPlayers(v bool)
	// Players returns a list of all players.
	Players() []Player
	// HostPlayer returns the host player.
	HostPlayer() Player
	// OnPlayerJoin registers a player join event handler.
	OnPlayerJoin(fnc func(p Player))
	// OnPlayerLeave registers a player leave event handler.
	OnPlayerLeave(fnc func(p Player))

	// ObjectTypeByID finds an object type by ID.
	ObjectTypeByID(id string) ObjectType
	// ObjectByID finds an object by ID.
	ObjectByID(id string) Object
	// ObjectGroupByID finds an object group by ID.
	ObjectGroupByID(id string) *ObjectGroup

	// WaypointByID finds a waypoint by ID.
	WaypointByID(id string) Waypoint
	// WaypointGroupByID finds a waypoint group by ID.
	WaypointGroupByID(id string) *WaypointGroup

	// WallAt finds a wall by its position.
	WallAt(pos types.Pointf) Wall
	// WallNear finds a wall near the position.
	WallNear(pos types.Pointf) Wall
	// WallAtGrid finds a wall by its grid position.
	WallAtGrid(pos image.Point) Wall
	// WallGroupByID finds a wall group by ID.
	WallGroupByID(id string) *WallGroup

	// AudioEffect creates an audio effect with a given name at a specified position. Position can be nil.
	AudioEffect(name string, pos Positioner)

	Global() Printer
	Console(error bool) Printer
}

var _ Game = BaseGame{}

// BaseGame implements Game, but panics on all the methods.
// Useful when you only want to define a part of the implementation.
type BaseGame struct{}

func (BaseGame) Frame() int {
	panic("implement me")
}

func (BaseGame) Time() time.Duration {
	panic("implement me")
}

func (BaseGame) BlindPlayers(blind bool) {
	panic("implement me")
}

func (BaseGame) CinemaPlayers(v bool) {
	panic("implement me")
}

func (BaseGame) Players() []Player {
	panic("implement me")
}

func (BaseGame) HostPlayer() Player {
	panic("implement me")
}

func (BaseGame) OnPlayerJoin(fnc func(p Player)) {
	panic("implement me")
}

func (BaseGame) OnPlayerLeave(fnc func(p Player)) {
	panic("implement me")
}

func (BaseGame) ObjectTypeByID(id string) ObjectType {
	panic("implement me")
}

func (BaseGame) ObjectByID(id string) Object {
	panic("implement me")
}

func (BaseGame) ObjectGroupByID(id string) *ObjectGroup {
	panic("implement me")
}

func (BaseGame) WaypointByID(id string) Waypoint {
	panic("implement me")
}

func (BaseGame) WaypointGroupByID(id string) *WaypointGroup {
	panic("implement me")
}

func (BaseGame) WallAt(pos types.Pointf) Wall {
	panic("implement me")
}

func (BaseGame) WallNear(pos types.Pointf) Wall {
	panic("implement me")
}

func (BaseGame) WallAtGrid(pos image.Point) Wall {
	panic("implement me")
}

func (BaseGame) WallGroupByID(id string) *WallGroup {
	panic("implement me")
}

func (BaseGame) AudioEffect(name string, pos Positioner) {}

func (BaseGame) Global() Printer {
	panic("implement me")
}

func (BaseGame) Console(error bool) Printer {
	panic("implement me")
}

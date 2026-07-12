package mapv0

import (
	"github.com/opennox/libs/script"
)

func (vm *api) initGame() {
	// Nox.LoadMap("wiz02a") — campaign-style transition to another map.
	// Requires the host game to implement script.MapSwitcher.
	vm.newFuncOn(vm.root, "LoadMap", func(name string) {
		sw, ok := vm.g.(script.MapSwitcher)
		if !ok {
			vm.s.RaiseError("LoadMap is not supported by this game")
			return
		}
		sw.SwitchMap(name)
	})

	// Faction control (script.Factions). Used by the open-world layer to make
	// the player's own class friendly while other factions stay hostile.

	// Nox.HostClass() -> "warrior"|"wizard"|"conjurer"|""
	vm.newFuncOn(vm.root, "HostClass", func() string {
		f, ok := vm.g.(script.Factions)
		if !ok {
			return ""
		}
		return f.HostPlayerClass()
	})
	// Nox.SetHostTeam("wizard") — put the host player on a named team.
	vm.newFuncOn(vm.root, "SetHostTeam", func(name string) {
		if f, ok := vm.g.(script.Factions); ok {
			f.SetHostPlayerTeam(name)
		}
	})
	// Nox.SetMapUnitsTeam("wizard") — put all placed NPCs on a named team.
	vm.newFuncOn(vm.root, "SetMapUnitsTeam", func(name string) {
		if f, ok := vm.g.(script.Factions); ok {
			f.SetAllUnitsTeam(name)
		}
	})

	// Nox.GiveSpellBook(x, y, "SPELL_MAGIC_MISSILE") — spawn a spell-reward
	// book that teaches the spell on pickup (script.SpellTeacher).
	vm.newFuncOn(vm.root, "GiveSpellBook", func(x, y float32, spell string) bool {
		t, ok := vm.g.(script.SpellTeacher)
		if !ok {
			return false
		}
		return t.GiveSpellBook(x, y, spell)
	})
}

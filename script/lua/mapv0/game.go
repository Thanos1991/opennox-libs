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
}

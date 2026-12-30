package backend

import "Vinta/pkg/winmem"

// CleanGameModeMemory invokes the reusable pkg/winmem package with the selected
// memory cleaning options, automatically excluding currently active game executables.
func (a *App) CleanGameModeMemory(opts winmem.Options) (winmem.Result, error) {
	exclude := append([]string(nil), opts.ExcludeProcesses...)
	for exe := range criticalSystemExes {
		exclude = append(exclude, exe)
	}
	stabMu.Lock()
	for exe := range stabActiveGameExes {
		exclude = append(exclude, exe)
	}
	stabMu.Unlock()
	for _, g := range findRunningListedGames() {
		if g.ExeName != "" {
			exclude = append(exclude, g.ExeName)
		}
	}
	opts.ExcludeProcesses = exclude
	return winmem.Clean(opts)
}

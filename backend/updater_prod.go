//go:build !devtest

package backend

// SimulateUpdateAvailable is a no-op outside devtest builds.
func (a *App) SimulateUpdateAvailable(_, _ string) error {
	return nil
}

// SimulateDownloadCycle is a no-op outside devtest builds.
func (a *App) SimulateDownloadCycle(_ bool) error {
	return nil
}

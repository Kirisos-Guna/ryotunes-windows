//go:build !windows

package shell

// quitDaemonOnClose leaves the daemon running: it keeps playing behind the
// tray and desktop media controls.
func (runtime *clientRuntime) quitDaemonOnClose() {}

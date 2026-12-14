package shell

import (
	"context"
	"time"

	"github.com/ryoku-dev/ryotunes/internal/protocol"
)

// quitDaemonOnClose ends the background service when the last window
// closes. On Linux it keeps playing behind the tray and MPRIS; Windows has
// neither, so a closed Ryotunes left the daemon, its music and the hidden
// Spotify player running with nothing on screen to stop them.
func (runtime *clientRuntime) quitDaemonOnClose() {
	select {
	case <-runtime.quit:
		return // the daemon is the one quitting
	default:
	}
	if runtime.client == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = runtime.client.Call(ctx, protocol.MethodQuit, nil, nil)
}

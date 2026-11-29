package shell

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/components/titlebar"
)

// frameVariant picks the window frame of the platform: traffic lights on
// macOS, a GNOME or KDE title bar on Linux, caption buttons on Windows.
func frameVariant() giode.TitleBarVariant { return titlebar.SystemVariant() }

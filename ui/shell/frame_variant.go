package shell

import "github.com/xmhrnx/giode/v2"

// frameVariant is the look of the top bar: the Mac one keeps room for
// the native traffic lights; elsewhere the bar sits under the native
// title bar and draws no buttons either way.
func frameVariant() giode.TitleBarVariant { return giode.TitleBarSystemVariant() }

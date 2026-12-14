package left

import (
	"testing"

	"github.com/xmhrnx/giode/v2"
)

func TestAssetTileRefresh(t *testing.T) {
	scope := t.Name()
	const id = "asset"
	defer giode.ForgetKeyed(scope, id)
	first := assetTile(scope, id, "component", "Original", "", func() {
		t.Error("the tile called its stale action")
	})
	clicked := false
	updated := assetTile(scope, id, "component", "Renamed", "", func() { clicked = true })
	if updated != first {
		t.Fatal("refresh discarded the button state")
	}
	updated.(*giode.PressableElement).Click()
	if !clicked {
		t.Error("the updated action did not run")
	}
}

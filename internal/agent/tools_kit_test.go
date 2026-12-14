package agent

import (
	"context"
	"encoding/json"
	"testing"

	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/internal/wireframe"
)

func TestCreateFrameForEveryDevice(t *testing.T) {
	e := editor.New(model.NewDocument("Devices"))
	host := &Host{Editor: e, Run: func(_ context.Context, fn func()) error { fn(); return nil }}
	for _, tool := range Tools(host) {
		if tool.Name != "create_frame" {
			continue
		}
		for i, d := range wireframe.Devices {
			args, err := json.Marshal(frameArgs{Device: d.Name})
			if err != nil {
				t.Fatal(err)
			}
			res, err := tool.Handler(t.Context(), args)
			if err != nil {
				t.Fatal(err)
			}
			if res.IsError || len(e.Page().Children) != i+1 {
				t.Fatalf("create %s: %+v", d.Name, res)
			}
			f := e.Page().Children[i]
			if f.Type != model.TypeFrame || f.Name != d.Name || f.W != d.Width || f.H != d.Height {
				t.Fatalf("%s: unexpected frame %s %g × %g", d.Name, f.Name, f.W, f.H)
			}
		}
		return
	}
	t.Fatal("missing create_frame tool")
}

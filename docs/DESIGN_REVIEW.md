# Design workflows and performance

## Workflows

The comparison used the published Penpot guide and Excalidraw's action definitions. The three workflows below address locating objects, matching visual treatments, and reusing a color. These were missing from the editor at [f10b667](https://github.com/xmhrnx/DesignTool/commit/f10b66782e438697bfc120b018c5d12ed7ed6158).

| Reference | Gap in DesignTool | How to use the new feature |
| --- | --- | --- |
| [Penpot layer search and filters](https://github.com/penpot/penpot-docs/blob/dae434432ed4a523ea1013666aa23451dbd12eb8/user-guide/layer-basics/index.njk#L199-L203) | Locating a nested layer required browsing the tree. | Use **Ctrl/⌘+F** or the search button in Layers. Search names and text on this page, including collapsed and hidden layers. Filter by layer type. Arrow keys or a click preview a match on the canvas. Enter or double-click reveals it in the tree. Esc closes search. |
| [Excalidraw style actions](https://github.com/excalidraw/excalidraw/blob/9743fa54f920249a594305c9306e8204b6dbeaf7/packages/excalidraw/actions/actionStyles.ts#L48-L108) | Copying a layer also copied its content. Matching existing objects required manual edits or a shared style. | Select one source and press **Ctrl/⌘+Shift+C**. Select one or more targets and press **Ctrl/⌘+Shift+V**. The Edit menu and right-click menu also offer these commands. Undo restores the whole selection in one step. |
| [Penpot eyedropper](https://github.com/penpot/penpot-docs/blob/dae434432ed4a523ea1013666aa23451dbd12eb8/user-guide/styling/index.njk#L52) | A swatch cannot capture an intermediate gradient color or a blended pixel. | Press **I** and click the canvas. With no selection the tool copies the hex value. With a selection it replaces fills, or strokes on open paths, and returns to Move. Undo restores all affected layers together. |

Style copying keeps a separate snapshot in the current document. It transfers the resolved fills, strokes, opacity, blend mode and effects, plus compatible corner and text styles. It preserves the target's text and placement. Auto-sized text can reflow. Copied values replace bindings for the affected properties. Use a shared style for a live link. Both style paste and color picking skip locked layers and descendants of locked containers.

The eyedropper composites with the PNG renderer over the displayed page background. It omits editor overlays such as handles and guides. Canvas approximations for shadows, zoomed-out detail, fonts and blend modes can differ from the sample. Large effects are downsampled to keep the sampling margin within 64 pixels.

## Stress results

Measured on Linux amd64, AMD EPYC 9V74, Go 1.26.6. Baseline and updated code used the same benchmark fixtures. Values are medians of six runs with GOMAXPROCS set to one after warm-up. Timing varies on a shared machine. The canvas benchmark includes Gio input routing and overlays. Scene benchmarks isolate drawing operations. They exclude GPU submission and display time.

| Workload | Before | After | Allocated per iteration, before → after |
| --- | ---: | ---: | ---: |
| Pan a 1280 × 720 canvas over 50,000 rectangles | 10.41 ms | 0.584 ms | 5,812 B → 2,132 B |
| Pan the scene alone, 480 × 320 viewport, 50,000 rectangles | 2.04 ms | 0.023 ms | 2,772 B → 1,091 B |
| Move one child in a frame of 4,000 visible rectangles | 4.42 ms | 1.33 ms | 3.24 MiB → 0 B |
| Move one child in a frame of 4,000 repeated vector icons | 5.07 ms | 2.21 ms | 1.97 MiB → 0 B |
| Lay out a 248 × 560 layer tree with 10,000 roots | 4.06 ms | 1.80 ms | 1,691 KiB → 365 KiB |
| Find outermost members of a 10,000-layer selection | 375 ms | 0.29 ms | 383 KiB → 80 KiB |

A separate test submitted each 480 × 320 scene to Gio using Mesa software rendering and synchronously read back the pixels. Median time for the 50,000-layer pan fell from **3.37 ms to 0.86 ms** per frame. The pixel test checks vector colors, transparency, clipping, and outline switching. These runs do not predict hardware GPU frame rates.

The image traversal visited 80 distinct 512 × 512 PNGs and drew 520 further frames on the last one. After garbage collection, the additional live Go heap fell from **80.05 MiB to 1.01 MiB**. The encoded document stayed alive throughout. This measures retained heap for this workload. Process RSS, graphics memory and peak decoding memory are separate quantities.

### What changed

- A page index groups adjacent bounds in paint order. The canvas, labels and grids share the visible set. Spatially scattered layers may see less benefit than this grid.
- Recordings are created on demand. Offscreen images expire sooner than ordinary layers, and the last recording releases its decoded pixels. Above 32 MiB of decoded scene images, offscreen image recordings are evicted immediately. Visible content can exceed this threshold. The separate raster texture cache retains up to 64 entries and 32 MiB.
- Rectangle clips avoid intermediate paths. Vector batches reuse transformed segments and check groups of bounds before testing individual overlaps. Identical SVG path data shares a bounded cache across layers.
- Layer search indexes names and text while open. Tree rows and drop positions are reused on unchanged frames. Large selections use an ID index, and expired undo records release their references.

### Reproduce

Run from the repository root with Giode installed. The canvas and scene benchmarks use 120 frames per sample. To compare against the baseline, copy `ui/canvas/layout_bench_test.go`, `ui/canvas/render/scene_bench_test.go` and `ui/canvas/render/pixels_test.go` into a checkout of the baseline commit linked above. Run the same commands in each checkout and compare the captured output with `benchstat`.

```sh
giode test -run '^$' -bench BenchmarkCanvasPan -benchmem -cpu=1 -benchtime=120x -count=6 ./ui/canvas
go test -run '^$' -bench BenchmarkScene -benchmem -cpu=1 -benchtime=120x -count=6 ./ui/canvas/render
go test -v -count=1 -run TestSceneImageTraversal ./ui/canvas/render
```

For the optional software rendering benchmark on Linux with Mesa, run the first command on both versions. Run the pixel regression test on the updated version.

```sh
EGL_PLATFORM=surfaceless LIBGL_ALWAYS_SOFTWARE=1 go test -tags rendercheck -run '^$' -bench BenchmarkSceneReadback -benchmem -benchtime=120x -cpu=1 -count=6 ./ui/canvas/render
EGL_PLATFORM=surfaceless LIBGL_ALWAYS_SOFTWARE=1 go test -tags rendercheck -run TestScenePixels ./ui/canvas/render
```

Additional checks in the updated tree cover layer filtering, image sampling, a 10,000-target style paste with undo and redo, and 4,000 frames across four documents. The tests check cache contents and drawing order without enforcing machine-specific speed or heap thresholds.

```sh
giode test -run '^$' -bench 'LayersTree|LayerSearch' -benchmem -cpu=1 -benchtime=250ms -count=6 ./ui/panels/left
go test -run '^$' -bench 'Selection10K|Select10K|Style|SamplePage|DecodeTexture' -benchmem -cpu=1 -benchtime=200ms -count=6 ./internal/editor ./internal/raster ./internal/raster/paint
go test -count=3 ./ui/canvas/render
giode test -vet=all ./...
giode test -race -short ./...
```

package autolayout

import (
	"math"

	"designtool/internal/model"
)

// arrangeGrid places children in equal columns, row after row: fill
// children take their cell's width (and height, when the frame's height
// sets the rows), others align in their cell.
func (p *Pass) arrangeGrid(n *model.Node) {
	l := n.Layout
	cols := max(1, l.Columns)
	var kids []*model.Node
	for _, c := range n.Children {
		if !c.Hidden && !c.LayoutChild.Absolute {
			kids = append(kids, c)
		}
	}
	rows := max(l.Rows, (len(kids)+cols-1)/cols)
	pad := l.Padding
	hugW := n.LayoutChild.SizingH == model.SizingHug
	hugH := n.LayoutChild.SizingV == model.SizingHug

	colW := (n.W - pad.Left - pad.Right - l.Gap*float64(cols-1)) / float64(cols)
	if hugW {
		colW = 0
		for _, c := range kids {
			colW = math.Max(colW, c.W)
		}
		p.set(n, n.X, n.Y, pad.Left+pad.Right+colW*float64(cols)+l.Gap*float64(cols-1), n.H)
	}
	colW = math.Max(colW, 0)
	for _, c := range kids {
		if c.LayoutChild.SizingH == model.SizingFill || l.PrimaryAlign == model.AlignStretch {
			p.setSize(c, axis{horizontal: true}, axis{horizontal: true}.clamp(c, colW))
		}
	}
	rowH := make([]float64, rows)
	fixedRows := !hugH && l.Rows > 0
	if fixedRows {
		h := (n.H - pad.Top - pad.Bottom - l.CounterGap*float64(rows-1)) / float64(rows)
		for r := range rowH {
			rowH[r] = math.Max(h, 0)
		}
	}
	for i, c := range kids {
		r := i / cols
		if fixedRows && (c.LayoutChild.SizingV == model.SizingFill || l.CounterAlign == model.AlignStretch) {
			p.setSize(c, axis{}, axis{}.clamp(c, rowH[r]))
		}
		if !fixedRows {
			rowH[r] = math.Max(rowH[r], c.H)
		}
	}
	if hugH {
		total := pad.Top + pad.Bottom + l.CounterGap*float64(max(rows-1, 0))
		for _, h := range rowH {
			total += h
		}
		p.set(n, n.X, n.Y, n.W, total)
	}
	y := pad.Top
	for r := 0; r < rows; r++ {
		for col := 0; col < cols; col++ {
			i := r*cols + col
			if i >= len(kids) {
				break
			}
			c := kids[i]
			x := pad.Left + float64(col)*(colW+l.Gap) + alignOffset(l.PrimaryAlign, colW-c.W)
			cy := y + alignOffset(l.CounterAlign, rowH[r]-c.H)
			p.set(c, math.Round(x*100)/100, math.Round(cy*100)/100, c.W, c.H)
		}
		y += rowH[r] + l.CounterGap
	}
}

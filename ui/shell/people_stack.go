package shell

import (
	"fmt"

	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// maxFaces is how many avatars the top bar shows before "+N".
const maxFaces = 4

// peopleStack shows who else is working on the file.
func peopleStack(s *session.Session) giode.Element {
	list := s.Team.List()
	me := s.Collab.MeID()
	var faces []giode.Element
	others := 0
	for _, p := range list {
		if p.ID == me {
			continue
		}
		others++
		if len(faces) >= maxFaces {
			continue
		}
		tip := p.Name
		if p.Kind == model.AuthorAgent {
			tip += " (AI agent)"
			if p.Action != "" {
				tip += " · " + p.Action
			}
		}
		face := giode.Box(giode.Styles{BorderRadius: 13, BorderWidth: 2, BorderColor: "theme.chrome", Margin: giode.Inset{Left: -6}},
			widgets.Avatar(p.Name, p.Kind, p.Color, 24))
		faces = append(faces, giode.Keyed("face-tip", p.ID+tip, func() giode.Element { return giode.Tooltip(face, tip) }))
	}
	if others > maxFaces {
		faces = append(faces, giode.Box(giode.Styles{Padding: giode.Inset{Left: 4}},
			giode.Text(fmt.Sprintf("+%d", others-maxFaces), theme.Small)))
	}
	if len(faces) == 0 {
		return giode.Box(giode.Styles{})
	}
	return giode.Row(giode.Styles{Align: giode.AlignCenter, Padding: giode.Inset{Left: 6}, Wrap: giode.WrapNoWrap}, faces...)
}

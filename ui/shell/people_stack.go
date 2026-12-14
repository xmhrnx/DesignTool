package shell

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/internal/model"
	"designtool/ui/session"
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
		face := participantFace(p)
		faces = append(faces, giode.Keyed("face-tip", p.ID+tip, func() giode.Element { return faceTooltip(face, tip) }))
	}
	if others > maxFaces {
		faces = append(faces, otherCount(others))
	}
	if len(faces) == 0 {
		return noParticipants()
	}
	return participantFaces(faces)
}

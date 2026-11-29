package collab

import "sync"

// subBuffer is how many events a slow subscriber may lag before it's
// dropped (it reconnects and catches up from the log).
const subBuffer = 512

// subscriber is one open event stream.
type subscriber struct {
	ch     chan []byte
	closed bool
}

// hub fans events out to the open streams.
type hub struct {
	mu   sync.Mutex
	subs map[*subscriber]bool
}

func newHub() *hub { return &hub{subs: map[*subscriber]bool{}} }

func (h *hub) add() *subscriber {
	s := &subscriber{ch: make(chan []byte, subBuffer)}
	h.mu.Lock()
	h.subs[s] = true
	h.mu.Unlock()
	return s
}

func (h *hub) remove(s *subscriber) {
	h.mu.Lock()
	if h.subs[s] {
		delete(h.subs, s)
		if !s.closed {
			s.closed = true
			close(s.ch)
		}
	}
	h.mu.Unlock()
}

// send delivers an event to every stream, dropping streams that fell
// behind.
func (h *hub) send(data []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.subs {
		select {
		case s.ch <- data:
		default:
			delete(h.subs, s)
			s.closed = true
			close(s.ch)
		}
	}
}

// closeAll ends every stream.
func (h *hub) closeAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.subs {
		if !s.closed {
			s.closed = true
			close(s.ch)
		}
		delete(h.subs, s)
	}
}

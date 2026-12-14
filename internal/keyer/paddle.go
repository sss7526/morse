package keyer

import "time"

// Iambic is an iambic keyer with element memory. Holding one paddle repeats
// its element; holding both alternates dits and dahs. Every press queues its
// element until the keyer sends it, so a tap released before the keyer gets
// to it still sounds, whether it lands during an element, during the space
// after one, or while the keyer is idle.
//
// The modes differ when both paddles are squeezed and then released during
// an element: mode A stops after that element, and mode B sends one more
// element of the other kind.
type Iambic struct {
	sender
	modeB bool

	down    [2]bool
	memory  [2]bool
	order   [2]uint64 // press sequence numbers, to start from the first-pressed paddle
	presses uint64
	sending bool
	current Element
	squeeze bool // both paddles were down at some point during the current element
}

func (k *Iambic) Press(e Element) {
	k.mu.Lock()
	defer k.mu.Unlock()
	i := e.index()
	if k.down[i] {
		return
	}
	k.down[i] = true
	k.memory[i] = true
	k.presses++
	k.order[i] = k.presses
	if k.sending && k.down[e.other().index()] {
		k.squeeze = true
	}
}

func (k *Iambic) Release(e Element) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.down[e.index()] = false
}

func (k *Iambic) Next() (time.Duration, time.Duration, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	e, ok := k.choose()
	k.sending = ok
	if !ok {
		k.squeeze = false
		return 0, 0, false
	}
	k.current = e
	k.memory[e.index()] = false
	k.squeeze = k.down[0] && k.down[1]
	return k.emit(e)
}

func (k *Iambic) wants(e Element) bool {
	return k.down[e.index()] || k.memory[e.index()]
}

func (k *Iambic) choose() (Element, bool) {
	if !k.sending {
		switch {
		case k.wants(Dit) && k.wants(Dah):
			if k.order[Dah.index()] < k.order[Dit.index()] {
				return Dah, true
			}
			return Dit, true
		case k.wants(Dit):
			return Dit, true
		case k.wants(Dah):
			return Dah, true
		}
		return 0, false
	}
	other := k.current.other()
	switch {
	case k.wants(other), k.modeB && k.squeeze:
		return other, true
	case k.wants(k.current):
		return k.current, true
	}
	return 0, false
}

func (k *Iambic) Reset() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.down = [2]bool{}
	k.memory = [2]bool{}
	k.squeeze = false
}

// tapQueue caps the elements a TapPaddle holds. A terminal without release
// events repeats a held key, and the cap stops the repeats from queuing
// seconds of elements.
const tapQueue = 8

// TapPaddle sends one element per press, in press order, at the set speed.
// It ignores releases, so it works on terminals that report presses only.
type TapPaddle struct {
	sender
	queue []Element
}

func (t *TapPaddle) Press(e Element) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.queue) < tapQueue {
		t.queue = append(t.queue, e)
	}
}

func (t *TapPaddle) Release(Element) {}

func (t *TapPaddle) Next() (time.Duration, time.Duration, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.queue) == 0 {
		return 0, 0, false
	}
	e := t.queue[0]
	t.queue = t.queue[1:]
	return t.emit(e)
}

func (t *TapPaddle) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.queue = nil
}

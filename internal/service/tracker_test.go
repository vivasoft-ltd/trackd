package service

import (
	"context"
	"testing"
	"time"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
)

func receive(t *testing.T, ch <-chan domain.Ping) (domain.Ping, bool) {
	t.Helper()
	select {
	case p, ok := <-ch:
		return p, ok
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for the channel")
		return domain.Ping{}, false
	}
}

func startTracker(t *testing.T) (*Tracker, chan<- domain.Ping, func()) {
	t.Helper()
	tr, in := NewTracker(), make(chan domain.Ping)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		tr.Run(ctx, in)
	}()
	return tr, in, func() { cancel(); <-done }
}

func TestTracker_deliversOnlyToTheMember(t *testing.T) {
	t.Parallel()

	tr, in, stop := startTracker(t)
	defer stop()

	alice, bob := uuid.New(), uuid.New()
	a1, _ := tr.Subscribe(alice)
	a2, _ := tr.Subscribe(alice)
	b, _ := tr.Subscribe(bob)

	in <- domain.Ping{MemberID: alice}
	for _, ch := range []<-chan domain.Ping{a1, a2} {
		if p, _ := receive(t, ch); p.MemberID != alice {
			t.Errorf("got ping for %s, want %s", p.MemberID, alice)
		}
	}
	if len(b) != 0 {
		t.Error("bob received alice's ping")
	}
}

func TestTracker_unsubscribe(t *testing.T) {
	t.Parallel()

	tr, in, stop := startTracker(t)
	defer stop()

	id := uuid.New()
	ch, unsubscribe := tr.Subscribe(id)
	unsubscribe()
	unsubscribe()

	if _, ok := receive(t, ch); ok {
		t.Fatal("channel open after unsubscribe")
	}
	in <- domain.Ping{MemberID: id} // must not panic on the closed channel
}

func TestTracker_slowSubscriberDoesNotBlock(t *testing.T) {
	t.Parallel()

	tr, in, stop := startTracker(t)
	defer stop()

	id := uuid.New()
	ch, _ := tr.Subscribe(id)
	for range trackerBuffer + 5 {
		in <- domain.Ping{MemberID: id} // blocks forever if dispatch waits on a full subscriber
	}
	if len(ch) != trackerBuffer {
		t.Errorf("buffered %d pings, want %d", len(ch), trackerBuffer)
	}
}

func TestTracker_stopClosesSubscribers(t *testing.T) {
	t.Parallel()

	tr, _, stop := startTracker(t)
	ch, unsubscribe := tr.Subscribe(uuid.New())
	stop()

	if _, ok := receive(t, ch); ok {
		t.Fatal("channel open after stop")
	}
	unsubscribe() // must not close the channel twice

	late, _ := tr.Subscribe(uuid.New())
	if _, ok := receive(t, late); ok {
		t.Fatal("subscription after stop is open")
	}
}

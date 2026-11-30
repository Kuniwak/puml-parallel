package csp

import (
	"runtime"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestASentValueIsReceivedByTheOtherParty(t *testing.T) {
	n := NewNetwork()
	sender := n.Party("c")
	receiver := n.Party("c")

	done := make(chan []any)
	go func() {
		_, vs := receiver.Choose(Offer{Channel: "c", Fields: []Field{Any}})
		done <- vs
	}()
	sender.Choose(Offer{Channel: "c", Fields: []Field{Is(1)}})

	if diff := cmp.Diff([]any{1}, <-done); diff != "" {
		t.Error(diff)
	}
}

func TestAGuardOfTheReceiverChoosesAmongTheValuesSent(t *testing.T) {
	n := NewNetwork()
	sender := n.Party("c")
	receiver := n.Party("c")

	done := make(chan []any)
	go func() {
		_, vs := receiver.Choose(Offer{Channel: "c", Fields: []Field{Any}, Guard: func(vs []any) bool { return vs[0] == 2 }})
		done <- vs
	}()
	i, _ := sender.Choose(
		Offer{Channel: "c", Fields: []Field{Is(1)}},
		Offer{Channel: "c", Fields: []Field{Is(2)}},
	)

	if i != 1 {
		t.Errorf("want the sender to take its offer 1, got %d", i)
	}
	if diff := cmp.Diff([]any{2}, <-done); diff != "" {
		t.Error(diff)
	}
}

func TestAnEventHappensOnlyWhenEveryPartyOfItsChannelOffersIt(t *testing.T) {
	n := NewNetwork()
	a := n.Party("c", "d")
	b := n.Party("c")
	c := n.Party("c", "d")

	go b.Choose(Offer{Channel: "c"})
	done := make(chan int)
	go func() {
		i, _ := c.Choose(Offer{Channel: "d"})
		done <- i
	}()
	waitUntilWaiting(t, n, 2)
	i, _ := a.Choose(Offer{Channel: "c"}, Offer{Channel: "d"})

	if i != 1 {
		t.Errorf("want d, which every party of it offers, got the offer %d", i)
	}
	<-done
}

func TestAnEventOfNoOtherPartyHappensAlone(t *testing.T) {
	n := NewNetwork()
	a := n.Party("c")
	n.Party("c")

	i, _ := a.Choose(Offer{Channel: "c"}, Offer{Channel: Tau})

	if i != 1 {
		t.Errorf("want tau, got the offer %d", i)
	}
}

func TestThreePartiesSynchroniseOnOneEvent(t *testing.T) {
	n := NewNetwork()
	parties := []*Party{n.Party("c"), n.Party("c"), n.Party("c")}

	done := make(chan []any, 3)
	for k, p := range parties {
		f := Any
		if k == 1 {
			f = Is("v")
		}
		go func() {
			_, vs := p.Choose(Offer{Channel: "c", Fields: []Field{f}})
			done <- vs
		}()
	}

	for range parties {
		if diff := cmp.Diff([]any{"v"}, <-done); diff != "" {
			t.Error(diff)
		}
	}
}

// waitUntilWaiting blocks until k parties of n wait in Choose.
func waitUntilWaiting(t *testing.T, n *Network, k int) {
	t.Helper()
	for {
		n.mu.Lock()
		w := 0
		for _, p := range n.parties {
			if p.waiting {
				w++
			}
		}
		n.mu.Unlock()
		if w >= k {
			return
		}
		runtime.Gosched()
	}
}

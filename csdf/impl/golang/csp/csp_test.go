package csp

import (
	"runtime"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestASentValueIsReceivedByTheOtherParty(t *testing.T) {
	sender, receiver := NewParty(), NewParty()
	NewNetwork(Parallel([]string{"c"}, sender, receiver))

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
	sender, receiver := NewParty(), NewParty()
	NewNetwork(Parallel([]string{"c"}, sender, receiver))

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

func TestAnEventHappensOnlyWhenEveryPartyItSynchronisesOnOffersIt(t *testing.T) {
	a, b, c := NewParty(), NewParty(), NewParty()
	n := NewNetwork(Parallel([]string{"c"}, b, Parallel([]string{"c", "d"}, a, c)))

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

func TestTauHappensAlone(t *testing.T) {
	a, b := NewParty(), NewParty()
	NewNetwork(Parallel([]string{"c"}, a, b))

	i, _ := a.Choose(Offer{Channel: "c"}, Offer{Channel: Tau})

	if i != 1 {
		t.Errorf("want tau, got the offer %d", i)
	}
}

func TestThreePartiesSynchroniseOnOneEvent(t *testing.T) {
	parties := []*Party{NewParty(), NewParty(), NewParty()}
	NewNetwork(Parallel([]string{"c"}, parties[0], parties[1], parties[2]))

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

func TestAnEventOutsideTheSynchronisationSetInterleaves(t *testing.T) {
	a, b, env := NewParty(), NewParty(), NewParty()
	NewNetwork(Parallel([]string{"c"}, env, Parallel(nil, a, b)))

	done := make(chan int, 1)
	go func() {
		a.Choose(Offer{Channel: "c"})
		done <- 1
	}()
	env.Choose(Offer{Channel: "c"})

	if got := <-done; got != 1 {
		t.Errorf("want a to take c with the environment alone, got %d", got)
	}
}

func TestAHiddenEventHappensWithoutTheEnvironment(t *testing.T) {
	a, b, env := NewParty(), NewParty(), NewParty()
	NewNetwork(Parallel([]string{"c"}, env, Hide([]string{"c"}, Parallel([]string{"c"}, a, b))))

	go b.Choose(Offer{Channel: "c"})
	i, _ := a.Choose(Offer{Channel: "c"})

	if i != 0 {
		t.Errorf("want c, got the offer %d", i)
	}
}

func TestAHiddenEventIsNotOfferedOutside(t *testing.T) {
	a, b1, b2 := NewParty(), NewParty(), NewParty()
	n := NewNetwork(Parallel([]string{"c"}, a, Hide([]string{"c"}, Parallel([]string{"c"}, b1, b2))))

	go b1.Choose(Offer{Channel: "c"})
	waitUntilWaiting(t, n, 1)
	i, _ := a.Choose(Offer{Channel: "c"}, Offer{Channel: Tau})

	if i != 1 {
		t.Errorf("want tau, since b1's c is hidden from a, got the offer %d", i)
	}
}

// waitUntil waits until ready holds of the parties of n.
func waitUntil(n *Network, ready func() bool) {
	for {
		n.mu.Lock()
		ok := ready()
		n.mu.Unlock()
		if ok {
			return
		}
		runtime.Gosched()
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

func TestAFieldFromOthersTakesTheValueItComputesOfThem(t *testing.T) {
	a, b := NewParty(), NewParty()
	NewNetwork(Parallel([]string{"c"}, a, b))
	tens := From([]int{0}, func(vs []any) (any, bool) { return vs[0].(int) * 10, true })

	go a.Choose(Offer{Channel: "c", Fields: []Field{Any, tens}})
	_, vs := b.Choose(Offer{Channel: "c", Fields: []Field{Is(2), Any}})

	if diff := cmp.Diff([]any{2, 20}, vs); diff != "" {
		t.Error(diff)
	}
}

func TestAFieldFromOthersRefusesTheEventWhenItHasNoValue(t *testing.T) {
	a, b := NewParty(), NewParty()
	n := NewNetwork(Parallel([]string{"c"}, a, b))
	none := From([]int{0}, func(vs []any) (any, bool) { return nil, false })

	go a.Choose(Offer{Channel: "c", Fields: []Field{Any, none}})
	waitUntilWaiting(t, n, 1)
	i, _ := b.Choose(Offer{Channel: "c", Fields: []Field{Is(2), Any}}, Offer{Channel: Tau})

	if i != 1 {
		t.Errorf("want tau, since c has no value of its field 1, got the offer %d", i)
	}
}

func TestTickHappensOnlyWhenEveryPartyOffersItWhateverTheSynchronisationSet(t *testing.T) {
	a, b := NewParty(), NewParty()
	n := NewNetwork(Parallel(nil, a, b))

	go a.Choose()
	waitUntilWaiting(t, n, 1)
	i, _ := b.Choose(Offer{Channel: Tick}, Offer{Channel: Tau})

	if i != 1 {
		t.Errorf("want tau, since a does not terminate, got the offer %d", i)
	}
}

func TestTickHappensWhenEveryPartyOffersIt(t *testing.T) {
	a, b := NewParty(), NewParty()
	n := NewNetwork(Parallel(nil, a, b))

	done := make(chan int)
	go func() {
		i, _ := a.Choose(Offer{Channel: Tick})
		done <- i
	}()
	waitUntilWaiting(t, n, 1)
	b.Choose(Offer{Channel: Tick})

	if i := <-done; i != 0 {
		t.Errorf("want a to take tick, got the offer %d", i)
	}
}

func TestAHidingChoosesAValueOfAFieldNoPartyFixesThatEveryGuardAdmits(t *testing.T) {
	// Arrange
	a, b := NewParty(), NewParty()
	small := Values(func() []int { return []int{0, 1, 2} })
	NewNetwork(Hide([]string{"c"}, Parallel([]string{"c"}, a, b), Domain{Channel: "c", Field: 0, Values: small}))
	done := make(chan []any)
	go func() {
		_, vs := a.Choose(Offer{Channel: "c", Fields: []Field{Any}, Guard: func(vs []any) bool { return vs[0].(int) > 0 }})
		done <- vs
	}()

	// Act
	_, vs := b.Choose(Offer{Channel: "c", Fields: []Field{Any}, Guard: func(vs []any) bool { return vs[0].(int) != 1 }})

	// Assert
	if diff := cmp.Diff([]any{2}, vs); diff != "" {
		t.Error(diff)
	}
	if diff := cmp.Diff([]any{2}, <-done); diff != "" {
		t.Error(diff)
	}
}

func TestAHidingRefusesAnEventNoValueOfWhoseUnfixedFieldEveryGuardAdmits(t *testing.T) {
	// Arrange
	a, b := NewParty(), NewParty()
	small := Values(func() []int { return []int{0, 1} })
	n := NewNetwork(Hide([]string{"c"}, Parallel([]string{"c"}, a, b), Domain{Channel: "c", Field: 0, Values: small}))
	go a.Choose(Offer{Channel: "c", Fields: []Field{Any}, Guard: func(vs []any) bool { return vs[0].(int) == 0 }})
	waitUntilWaiting(t, n, 1)

	// Act
	i, _ := b.Choose(Offer{Channel: "c", Fields: []Field{Any}, Guard: func(vs []any) bool { return vs[0].(int) == 1 }}, Offer{Channel: Tau})

	// Assert
	if i != 1 {
		t.Errorf("want tau, since no value of c's field is admitted by both, got the offer %d", i)
	}
}

func TestChooseOrWithdrawsTheOffersOnceCancelled(t *testing.T) {
	// Setup
	a, b := NewParty(), NewParty()
	n := NewNetwork(Parallel([]string{"c"}, a, b))
	cancel := make(chan struct{})
	done := make(chan int)
	go func() {
		i, _ := a.ChooseOr(cancel, Offer{Channel: "c"})
		done <- i
	}()
	waitUntilWaiting(t, n, 1)

	// Execute
	close(cancel)
	withdrawn := <-done
	i, _ := b.Choose(Offer{Channel: "c"}, Offer{Channel: Tau})

	// Assert
	if withdrawn != -1 {
		t.Errorf("want -1 for the offers withdrawn, got %d", withdrawn)
	}
	if i != 1 {
		t.Errorf("want tau, since a withdrew c, got the offer %d", i)
	}
}

func TestChooseOrIsChooseUntilCancelled(t *testing.T) {
	// Setup
	a, b := NewParty(), NewParty()
	NewNetwork(Parallel([]string{"c"}, a, b))
	go b.Choose(Offer{Channel: "c", Fields: []Field{Is(1)}})

	// Execute
	i, vs := a.ChooseOr(make(chan struct{}), Offer{Channel: "c", Fields: []Field{Any}})

	// Assert
	if i != 0 {
		t.Errorf("want c, got the offer %d", i)
	}
	if diff := cmp.Diff([]any{1}, vs); diff != "" {
		t.Error(diff)
	}
}

func TestChooseUnlessRefusedIsRefusedOnceNoPartyCanMoveAny(t *testing.T) {
	// Setup
	a, b := NewParty(), NewParty()
	NewNetwork(Parallel([]string{"c", "d"}, a, b))
	go b.Choose(Offer{Channel: "d"})

	// Execute
	i, _ := a.ChooseUnlessRefused(Offer{Channel: "c"})

	// Assert
	if i != -1 {
		t.Errorf("want -1, c refused, got the offer %d", i)
	}
}

func TestChooseUnlessRefusedWaitsForAPartyStillRunning(t *testing.T) {
	// Setup: b runs its own code until a waits, and then offers c.
	a, b := NewParty(), NewParty()
	n := NewNetwork(Parallel([]string{"c"}, a, b))
	go func() {
		waitUntil(n, func() bool { return a.waiting })
		b.Choose(Offer{Channel: "c"})
	}()

	// Execute
	i, _ := a.ChooseUnlessRefused(Offer{Channel: "c"})

	// Assert
	if i != 0 {
		t.Errorf("want c, which b offers once it runs, got the offer %d", i)
	}
}

func TestChooseUnlessRefusedWaitsForAPartyTakingTau(t *testing.T) {
	// Setup
	a, b := NewParty(), NewParty()
	NewNetwork(Parallel([]string{"c"}, a, b))
	go func() {
		b.Choose(Offer{Channel: Tau})
		b.Choose(Offer{Channel: "c"})
	}()

	// Execute
	i, _ := a.ChooseUnlessRefused(Offer{Channel: "c"})

	// Assert
	if i != 0 {
		t.Errorf("want c, which b offers after tau, got the offer %d", i)
	}
}

func TestChooseUnlessRefusedLeavesTheOffersWithdrawn(t *testing.T) {
	// Setup
	a, b := NewParty(), NewParty()
	NewNetwork(Parallel([]string{"c", "d"}, a, b))
	go b.Choose(Offer{Channel: "d"})
	a.ChooseUnlessRefused(Offer{Channel: "c"})

	// Execute
	i, _ := a.ChooseUnlessRefused(Offer{Channel: "c"}, Offer{Channel: "d"})

	// Assert
	if i != 1 {
		t.Errorf("want d, got the offer %d", i)
	}
}

func TestChooseUnlessRefusedIsRefusedAfterTick(t *testing.T) {
	// Setup
	a, b := NewParty(), NewParty()
	NewNetwork(Parallel([]string{"c"}, a, b))
	go b.Choose(Offer{Channel: Tick})
	a.Choose(Offer{Channel: Tick})

	// Execute
	i, _ := a.ChooseUnlessRefused(Offer{Channel: "c"})

	// Assert
	if i != -1 {
		t.Errorf("want -1, c refused after ✓, got the offer %d", i)
	}
}

func TestChooseUnlessRefusedWaitsForAPartyAnEventWoke(t *testing.T) {
	// Setup: b waits on x; q takes x with it, waking b, and waits on y,
	// which nothing offers; b offers c only once a and q both wait.
	a, b, q := NewParty(), NewParty(), NewParty()
	n := NewNetwork(Parallel([]string{"c"}, a, Parallel([]string{"x", "y"}, b, q)))
	offered := make(chan struct{})
	go func() {
		b.Choose(Offer{Channel: "x"})
		<-offered
		b.Choose(Offer{Channel: "c"})
	}()
	waitUntilWaiting(t, n, 1)
	go func() {
		q.Choose(Offer{Channel: "x"})
		q.Choose(Offer{Channel: "y"})
	}()
	go func() {
		waitUntil(n, func() bool { return a.waiting && q.waiting && !b.waiting })
		close(offered)
	}()

	// Execute
	i, _ := a.ChooseUnlessRefused(Offer{Channel: "c"})

	// Assert
	if i != 0 {
		t.Errorf("want c, which b offers once x woke it, got the offer %d", i)
	}
}

func TestChooseUnlessRefusedWaitsForAPartyThatCanBeCancelled(t *testing.T) {
	// Setup: a waits on d, which nothing offers, until cancelled, and then
	// offers c.
	a, b := NewParty(), NewParty()
	n := NewNetwork(Parallel([]string{"c", "d"}, a, b))
	cancel := make(chan struct{})
	go func() {
		a.ChooseOr(cancel, Offer{Channel: "d"})
		a.Choose(Offer{Channel: "c"})
	}()
	waitUntil(n, func() bool { return a.waiting })
	go func() {
		waitUntil(n, func() bool { return b.waiting })
		close(cancel)
	}()

	// Execute
	i, _ := b.ChooseUnlessRefused(Offer{Channel: "c"})

	// Assert
	if i != 0 {
		t.Errorf("want c, which a offers once cancelled, got the offer %d", i)
	}
}

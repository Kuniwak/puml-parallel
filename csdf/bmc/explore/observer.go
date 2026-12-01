package explore

// observer is told what a walk takes at the edges it steps by
// (csdfbmc/explore.py, EdgeStats): between enter and leave, what it takes
// at that edge; anything else it is told outside them is no edge's.
type observer interface {
	// enter begins the steps of the edge of the index i from a state, and
	// leave ends them.
	enter(i int)
	leave()
	// tried is told the values of the fields in the full product the walk
	// ranges over, offered each value of them the guard's steps leave.
	tried(n int)
	offered()
	// conjunct is told each conjunct of the guard evaluated.
	conjunct()
	// held is told a value the whole guard held of and the successors it
	// gave.
	held(successors int)
	// checked is told each valuation after the step checked against the
	// post.
	checked()
	// ranged is told what nothing determined, which ranged over its type,
	// as a message names it.
	ranged(what string)
}

// noObserver is told everything and counts nothing.
type noObserver struct{}

func (noObserver) enter(int)     {}
func (noObserver) leave()        {}
func (noObserver) tried(int)     {}
func (noObserver) offered()      {}
func (noObserver) conjunct()     {}
func (noObserver) held(int)      {}
func (noObserver) checked()      {}
func (noObserver) ranged(string) {}

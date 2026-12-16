package starter

/*

DEPRECATED - Use GoLib/Process/startable instead - it's also stoppable!

Embed, include, or implement this interface for constructs that require a single, initial Start
operation to initialize their state. There is also constructor function support to optionally
pass in additional Startable interfaces which must be started before we can consider ourselves to be
started.

*/

type StartableIfc interface {
	AddStartables(startables ...StartableIfc) *Startable
	Start() error
	IsStarted() bool
}

// Exported to support embedding
type Startable struct {
	isStarted         bool
	startables        []StartableIfc
	startablesStarted []bool
}

// -------------------------------------------------------------------------------------------------
// Factory functions
// -------------------------------------------------------------------------------------------------

func NewStartable(startables ...StartableIfc) *Startable {
	s := Startable{
		startables: make([]StartableIfc, 0),
	}
	return s.AddStartables(startables...)
}

// -------------------------------------------------------------------------------------------------
// StartableIfc
// -------------------------------------------------------------------------------------------------

func (r *Startable) AddStartables(startables ...StartableIfc) *Startable {
	for _, startable := range startables {
		r.startables = append(r.startables, startable)
	}
	return r
}

// Start everything; nil error indicates success
func (r *Startable) Start() error {
	// If we already started successfully, yay!
	if r.isStarted {
		return nil
	}

	// Preserve completed child starts when retrying after a later child fails.
	if len(r.startablesStarted) != len(r.startables) {
		started := make([]bool, len(r.startables))
		copy(started, r.startablesStarted)
		r.startablesStarted = started
	}

	// For each startable...
	for i, startable := range r.startables {
		// If it's already started, yay!
		if r.startablesStarted[i] {
			continue
		}

		// Try to start it, return error on failure
		if err := startable.Start(); nil != err {
			return err
		}

		// It started, yay! Make a mental note
		r.startablesStarted[i] = true
	}

	r.isStarted = true
	return nil
}

func (r *Startable) IsStarted() bool {
	return r.isStarted
}

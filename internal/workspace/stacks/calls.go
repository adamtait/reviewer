// SPDX-License-Identifier: MIT

package stacks

import "context"

// MaxCalls is the most GitHub calls the stack service makes at once, across
// every request. Opening a 50-layer stack asks for about 50 compares; without a
// bound, a few readers opening stacks together would send hundreds of calls at
// once on behalf of a handful of tokens.
const MaxCalls = 8

// Calls bounds the stack service's concurrent GitHub calls. One is made at
// start-up and shared.
type Calls struct{ slots chan struct{} }

// NewCalls returns a bound of MaxCalls.
func NewCalls() *Calls { return &Calls{slots: make(chan struct{}, MaxCalls)} }

// Do runs call once a slot is free, or returns ctx's error if ctx ends first.
func (c *Calls) Do(ctx context.Context, call func() error) error {
	select {
	case c.slots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-c.slots }()
	return call()
}

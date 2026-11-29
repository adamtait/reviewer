// SPDX-License-Identifier: MIT

package stacks

// ExpireCopiesForTest drops every stack copy the guard holds, as if 15 seconds
// had passed. It is for other packages' tests; nothing in the service calls it.
func ExpireCopiesForTest(s *Service) {
	s.mu.Lock()
	defer s.mu.Unlock()
	clear(s.copies)
}

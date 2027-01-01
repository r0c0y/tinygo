package main

// The iterator calls yield from one place, so the call that returns it, the
// call of the iterator and the loop body are all marked alwaysinline when
// optimizing. See TestRangeFuncInlining.
func backward(s []int) func(func(int, int) bool) {
	return func(yield func(int, int) bool) {
		for i := len(s) - 1; i >= 0; i-- {
			if !yield(i, s[i]) {
				return
			}
		}
	}
}

func lastIndex(s []int, x int) int {
	for i, v := range backward(s) {
		if v == x {
			return i
		}
	}
	return -1
}

// reversed returns the result of a helper that returns the iterator, as
// strings.SplitSeq does, so the call of the helper is marked too.
func reversed(s []int) func(func(int, int) bool) {
	return backward(s)
}

func lastIndexReversed(s []int, x int) int {
	for i, v := range reversed(s) {
		if v == x {
			return i
		}
	}
	return -1
}

// adder returns the result of a helper that returns a closure that is not an
// iterator, so the call of the helper is not marked.
func adder(n int) func(int) int {
	return makeAdder(n)
}

func makeAdder(n int) func(int) int {
	return func(x int) int {
		return x + n
	}
}

// The iterator calls yield from two places, so the loop body is not marked.
func twice(yield func(int) bool) {
	if !yield(1) {
		return
	}
	yield(2)
}

func sumTwice() (n int) {
	for v := range twice {
		n += v
	}
	return n
}

// The iterator is //go:noinline, so nothing is marked.
//
//go:noinline
func once(yield func(int) bool) {
	yield(1)
}

func sumOnce() (n int) {
	for v := range once {
		n += v
	}
	return n
}

// The loop body calls recover, which only works in the deferred function
// itself, so the loop body is not marked.
func recoverEach(s []int) {
	for range backward(s) {
		recover()
	}
}

// Each loop over count inlines a copy of it. That makes thrice too large for
// -opt=z, although it is small itself, so only -opt=2 marks the loop over it.
func count(yield func(int) bool) {
	for i := range 3 {
		if !yield(i) {
			return
		}
	}
}

func thrice(yield func(int) bool) {
	for v := range count {
		if !yield(v) {
			return
		}
	}
	for v := range count {
		if !yield(v * 2) {
			return
		}
	}
	for v := range count {
		if !yield(v * 3) {
			return
		}
	}
}

func sumThrice() (n int) {
	for v := range thrice {
		n += v
	}
	return n
}

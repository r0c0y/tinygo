package main

type empty [0]float64

//go:noinline
func zeroArray() (float64, empty) {
	e := empty{}
	return 1, e
}

//go:noinline
func zeroStruct() (int, struct{}) {
	s := struct{}{}
	return 1, s
}

//go:noinline
func zeroParam(e empty, n int) int {
	return len(e) + n
}

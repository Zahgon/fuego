package main

type MyError struct {
	Err error // developer readable error message
}

func (e MyError) Status() int { _ = "STUB: not implemented"; return 0 }

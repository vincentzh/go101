package main

func Triple(n int) (r int) {
	defer func() {
		r += n
	}()
	return n + n
}

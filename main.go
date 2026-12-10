package main

import "fmt"

func main() {
	s := make([]int, 2, 3)
	t := append(s, 7)
	u := append(s, 9)
	fmt.Println(t[2], u[2])
	v := append(t, 1)
	fmt.Println(v[2])
}

package shapes

type Shape interface {
	Area() float64

	Perimeter() float64
}

type Rectangle struct {
	Width  int
	Height int
}

type Circle struct {
	Radius int
}

type Square struct {
	Side int
}

type Triangle struct {
	SideA int
	SideB int
	SideC int
}


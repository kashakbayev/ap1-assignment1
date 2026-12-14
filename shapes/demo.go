package shapes

import "fmt"

func Demo() {
	r := Rectangle{Width: 3.5, Height: 4.0}
	c := Circle{Radius: 3.0}
	s := Square{Side: 5}
	t := Triangle{SideA: 3.0, SideB: 4.0, SideC: 5.0}
	shapeList := []Shape{r, c, s, t}

	for _, sh := range shapeList {
		name := ""

		switch sh.(type) {
		case Rectangle:
			name = "Rectangle"
		case Circle:
			name = "Circle"
		case Square:
			name = "Square"
		case Triangle:
			name = "Triangle"
		}

		fmt.Printf("%-10s area: %5.2f  perimeter: %5.2f\n", name, sh.Area(), sh.Perimeter())
	}
}

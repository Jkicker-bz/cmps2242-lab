package main

import (
	"fmt"
)

func main() {
	rect := Rectangle{Width: 10, Height: 5}
	circ := Circle{Radius: 8}
	tria := Triangle{Base: 10, Height: 6}

	// Calling Methods for Each Shape
	fmt.Printf("Rectangle: Area = %.2f, Perimeter = %.2f\n", rect.Area(), rect.Perimeter())
	fmt.Printf("Circle: Area = %.2f, Perimeter = %.2f\n", circ.Area(), circ.Perimeter())
	fmt.Printf("Triangle: Area = %.2f, Perimeter = %.2f\n", tria.Area(), tria.Perimeter())

	// Scale Method
	fmt.Println("\n Scaling Triangle by a factor 2 . . .")
	tria.Scale(2.0)
	fmt.Printf("Triangle (After Scale): Base= %.2f, Height= %.2f, New area= %.2f\n", tria.Base, tria.Height, tria.Area())
}

package main

import "math"

// Creating the type structs
type Rectangle struct {
	Height float64
	Width  float64
}

type Circle struct {
	Radius float64
}

type Triangle struct {
	Base   float64
	Height float64
}

// Value Receivers
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func (t Triangle) Area() float64 {
	return 0.5 * t.Base * t.Height
}
func (t Triangle) Perimeter() float64 {
	return 3 * t.Base
}

// Methods with pointer Receivers

func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

func (c *Circle) Scale(factor float64) {
	c.Radius *= factor
}

func (t *Triangle) Scale(factor float64) {
	t.Base *= factor
	t.Height *= factor
}

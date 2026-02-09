package main

import (
	"math"
	"testing"
)

// Helper for float comparison 
const epsilon = 1e-9

// Test Area
func TestRectangleArea(t *testing.T) {
	r := Rectangle{Width: 10, Height: 5}
	result := r.Area()
	expected := 50.0
	if math.Abs(result-expected) > epsilon {
		t.Errorf("Expected %v, result %v", result, expected)
	}
}
func TestRectanglePerimeter(t *testing.T) {
	r := Rectangle{Width: 10, Height: 5}
	result := r.Perimeter()
	expected := 30.0
	if math.Abs(expected-result) > epsilon {
		t.Errorf("Expected %v, result %v", result, expected)
	}
}

func TestCircleArea(t *testing.T) {
	c := Circle{Radius: 7}
	result := c.Area()
	expected := math.Pi * 7 * 7
	if math.Abs(expected-result) > epsilon {
		t.Errorf("Expected %v, result %v", result, expected)
	}
}
func TestCirclePerimeter(t *testing.T) {
	c := Circle{Radius: 7}
	result := c.Perimeter()
	expected := 2 * math.Pi * 7
	if math.Abs(expected-result) > epsilon {
		t.Errorf("Expected %v, result %v", result, expected)
	}
}

func TestTriangleArea(t *testing.T) {
	tr := Triangle{Base: 10, Height: 8}
	result := tr.Area()
	expected := 40.0
	if math.Abs(expected-result) > epsilon {
		t.Errorf("Expected %v, result %v", result, expected)
	}
}
func TestTrianglePerimeter(t *testing.T) {
	tr := Triangle{Base: 10, Height: 8}
	result := tr.Perimeter()
	expected := 30.0
	if math.Abs(expected-result) > epsilon {
		t.Errorf("Expected %v, result %v", result, expected)
	}
}
// Test Scales
func TestScale(t *testing.T) {
	// Rectangle
	r := Rectangle{Width: 10, Height: 5}
	r.Scale(2.0)
	if (math.Abs(r.Width-20.0) > epsilon || math.Abs(r.Height-10.0) > epsilon) {
		t.Errorf("Rectangle Scale failed: got width %v height %v", r.Width, r.Height)
	}

	// Circle
	c := Circle{Radius: 10}
	c.Scale(0.5)
	if math.Abs(c.Radius-5.0) > epsilon {
		t.Errorf("Circle Scale failed: got radius %v", c.Radius)
	}

	// Triangle
	tr := Triangle{Base: 10, Height: 8}
	tr.Scale(3.0)
	if (math.Abs(tr.Base-30.0) > epsilon || math.Abs(tr.Height-24.0) > epsilon) {
		t.Errorf("Triangle Scale failed: got base %v height %v", tr.Base, tr.Height)
	}
}
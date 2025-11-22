// Question 7: Interface with perimeter method for Shape
package main

import (
    "fmt"
    "math"
)

// Define the Shape interface with Area and Perimeter methods
type Shape interface {
    Area() float64
    Perimeter() float64
}

// Circle type with radius
type Circle struct {
    Radius float64
}

// Implement the Area method for Circle
func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}

// Implement the Perimeter method for Circle
func (c Circle) Perimeter() float64 {
    return 2 * math.Pi * c.Radius
}

// Rectangle type with width and height
type Rectangle struct {
    Width, Height float64
}

// Implement the Area method for Rectangle
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

// Implement the Perimeter method for Rectangle
func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

func main() {
    var s Shape

    c := Circle{Radius: 5}
    r := Rectangle{Width: 3, Height: 4}

    s = c
    fmt.Printf("Area of circle: %.2f\n", s.Area())
    fmt.Printf("Perimeter of circle: %.2f\n", s.Perimeter())

    s = r
    fmt.Printf("Area of rectangle: %.2f\n", s.Area())
    fmt.Printf("Perimeter of rectangle: %.2f\n", s.Perimeter())
}

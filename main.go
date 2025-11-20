package main

import (
	"errors"
	"fmt"
	"go-tutorial/greetings"
	"math"
)

// Shape declares behavior for anything that can report an area and perimeter.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle is a concrete type (like a class in OOP terms).
type Rectangle struct {
	Width  float64
	Height float64
}

// Circle is another concrete type.
type Circle struct {
	Radius float64
}

// Area method tied to Rectangle (value receiver).
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Perimeter method tied to Rectangle.
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Area method for Circle.
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Perimeter (circumference) for Circle.
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// printShape accepts the Shape interface. Any type implementing Area() and Perimeter()
// can be passed in.
func printShape(s Shape) {
	fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

// NewRectangle is a constructor function — idiomatic in Go.
func NewRectangle(w, h float64) *Rectangle {
	return &Rectangle{Width: w, Height: h}
}

// Scale multiplies dimensions by factor. Use pointer receiver so it modifies the original.
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

// Notifier is an abstraction for sending messages.
type Notifier interface {
	Send(to string, msg string) error
}

// EmailNotifier is a concrete implementation of Notifier.
type EmailNotifier struct {
	SMTPServer string
}

// SMSNotifier is another concrete implementation.
type SMSNotifier struct {
	Provider string
}

// Send for EmailNotifier (dummy implementation).
func (e EmailNotifier) Send(to, msg string) error {
	if to == "" {
		return errors.New("email address empty")
	}
	fmt.Printf("[Email via %s] to=%s msg=%s\n", e.SMTPServer, to, msg)
	return nil
}

// Send for SMSNotifier (dummy implementation).
func (s SMSNotifier) Send(to, msg string) error {
	if to == "" {
		return errors.New("phone number empty")
	}
	fmt.Printf("[SMS via %s] to=%s msg=%s\n", s.Provider, to, msg)
	return nil
}

// UserService uses Notifier via interface — this is constructor injection.
type UserService struct {
	notifier Notifier
}

// NewUserService creates a UserService with any Notifier implementation.
func NewUserService(n Notifier) *UserService {
	return &UserService{notifier: n}
}

// NotifyUser is business logic that uses the injected notifier.
func (us *UserService) NotifyUser(dest, message string) error {
	// business checks...
	if dest == "" {
		return errors.New("destination required")
	}
	return us.notifier.Send(dest, message)
}

func main() {
	// Use the local greetings package (same module)
	fmt.Println(greetings.Hello("Kazi"))

	// Demonstrate earlier shapes
	r := NewRectangle(3, 4)
	printShape(r)

	c := Circle{Radius: 2.5}
	printShape(c)

	// Demonstrate notifier usage
	email := EmailNotifier{SMTPServer: "smtp.example.com"}
	us := NewUserService(email)
	_ = us.NotifyUser("user@example.com", "Welcome!")
}

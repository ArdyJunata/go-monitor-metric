package domain

// Category represents a shoe category in the SneakFeet catalogue.
type Category struct {
	ID   string
	Name string // "Running" | "Casual" | "Sport" | "Limited Edition"
	Slug string // "running" | "casual" | "sport" | "limited-edition"
}

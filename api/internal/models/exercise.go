package models

// Exercise represents a single exercise entry from the JSON files.
type Exercise struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	NameRu          string   `json:"name_ru,omitempty"`
	Force           string   `json:"force"`
	Level           string   `json:"level"`
	Mechanic        *string  `json:"mechanic"`
	Equipment       *string  `json:"equipment"`
	PrimaryMuscles  []string `json:"primaryMuscles"`
	SecondaryMuscles []string `json:"secondaryMuscles"`
	Instructions    []string `json:"instructions"`
	InstructionsRu  []string `json:"instructions_ru,omitempty"`
	Category        string   `json:"category"`
	Images          []string `json:"images"`
}

// FilterParams holds query parameters for the /exercises endpoint.
type FilterParams struct {
	Muscle    string
	Level     string
	Category  string
	Equipment string
	Search    string
	Lang      string // "ru", "en", or "" (both)
}

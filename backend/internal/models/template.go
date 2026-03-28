package models

// Template describes an environment template (mern, react, go-api).
type Template struct {
	Name        string    `json:"name" yaml:"name"`
	Description string    `json:"description" yaml:"description"`
	Version     string    `json:"version" yaml:"version"`
	Services    []Service `json:"services" yaml:"services"`
}

// Service describes one container within a template.
type Service struct {
	Name       string            `json:"name" yaml:"name"`
	Image      string            `json:"image" yaml:"image"`
	Port       int               `json:"port" yaml:"port"`
	Env        map[string]string `json:"env,omitempty" yaml:"env,omitempty"`
	Persistent bool              `json:"persistent,omitempty" yaml:"persistent,omitempty"`
	ServedAt   string            `json:"servedAt,omitempty" yaml:"servedAt,omitempty"`
}

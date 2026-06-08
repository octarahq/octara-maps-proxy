package models

type GeoPoint struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type StepParams struct {
	Network   string `json:"network,omitempty"`
	Line      string `json:"line,omitempty"`
	Direction string `json:"direction,omitempty"`
}

type TransitStep struct {
	Key               string      `json:"key"`
	Params            *StepParams `json:"params"`
	Mode              string      `json:"mode"`
	Type              string      `json:"type"`
	DepartureDateTime string      `json:"departure_date_time"`
	ArrivalDateTime   string      `json:"arrival_date_time"`
	LineName          string      `json:"line_name"`
	LineColor         string      `json:"line_color"`
	Duration          int         `json:"duration"`
	Polyline          []GeoPoint  `json:"polyline"`
}

type TransitJourney struct {
	TotalDuration     int           `json:"total_duration"`
	DepartureDateTime string        `json:"departure_date_time"`
	ArrivalDateTime   string        `json:"arrival_date_time"`
	Steps             []TransitStep `json:"steps"`
}


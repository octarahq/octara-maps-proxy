package db

import "time"

type Stop struct {
	StopID string `gorm:"primaryKey"`
	Name   string `gorm:"index"`
	Lat    float64
	Lon    float64
}

type Route struct {
	RouteID   string `gorm:"primaryKey"`
	ShortName string `gorm:"index"`
	LongName  string
	Color     string
}

type Shape struct {
	ShapeID string `gorm:"primaryKey"`
	Points  string `gorm:"type:text"`
}

type Trip struct {
	TripID    string `gorm:"primaryKey"`
	RouteID   string `gorm:"index"`
	Route     Route  `gorm:"foreignKey:RouteID;references:RouteID"`
	Headsign  string
	ShapeID   string `gorm:"index"`
	Shape     Shape  `gorm:"foreignKey:ShapeID;references:ShapeID"`
	ServiceID string
	Service   Service    `gorm:"foreignKey:ServiceID;references:ServiceID"`
	StopTimes []StopTime `gorm:"foreignKey:TripID;references:TripID"`
}

type StopTime struct {
	TripID       string `gorm:"primaryKey;index"`
	Trip         Trip   `gorm:"foreignKey:TripID;references:TripID"`
	StopID       string `gorm:"primaryKey;index"`
	Stop         Stop   `gorm:"foreignKey:StopID;references:StopID"`
	StopSequence int    `gorm:"primaryKey"`
	ArrivalTime  int    `gorm:"index"`
}

type Service struct {
	ServiceID string `gorm:"primaryKey"`
	Monday    bool
	Tuesday   bool
	Wednesday bool
	Thursday  bool
	Friday    bool
	Saturday  bool
	Sunday    bool
	StartDate int
	EndDate   int
}

type ServiceException struct {
	ServiceID     string  `gorm:"primaryKey"`
	Service       Service `gorm:"foreignKey:ServiceID"`
	Date          string  `gorm:"primaryKey"`
	ExceptionType int
}

type TrafficEvent struct {
	ID          string `gorm:"primaryKey"`
	Type        string
	Severity    string
	Lat         float64
	Lon         float64
	RoadName    string
	Description string
	CreatedAt   time.Time
	IsEnded     bool `gorm:"index"`
}

package db

import (
	"log"
	"os"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Hazard struct {
	ID      int     `gorm:"primaryKey;autoIncrement"`
	Type    string  `gorm:"index"`
	Subtype string
	Lat     float64 `gorm:"index:idx_lat_lon"`
	Lon     float64 `gorm:"index:idx_lat_lon"`
}

type DB struct {
	GormDB *gorm.DB
}

func New() *DB {
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Error,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	db, err := gorm.Open(sqlite.Open("transit.db"), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		log.Fatalf("Echec de la connexion à la base de donnees: %v", err)
	}

	err = db.AutoMigrate(
		&Stop{}, &Route{}, &Shape{}, &Trip{}, &StopTime{}, &Service{}, &ServiceException{},
		&TrafficEvent{}, &Hazard{},
	)
	if err != nil {
		log.Fatalf("Erreur lors de la migration de la base de donnees: %v", err)
	}

	return &DB{
		GormDB: db,
	}
}

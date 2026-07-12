package trafic

import (
	"log"
	"octara-maps-proxy/internal/db"
	"time"

	"gorm.io/gorm/clause"
)

func MapSituationToEvent(s Situation) db.TrafficEvent {
	createdAt, _ := time.Parse(time.RFC3339, s.SituationRecord.CreationTime)

	lat := s.SituationRecord.Location.Point.Latitude
	lon := s.SituationRecord.Location.Point.Longitude
	if lat == 0 && lon == 0 {
		lat = s.SituationRecord.Location.PointDisplay.Latitude
		lon = s.SituationRecord.Location.PointDisplay.Longitude
	}

	road := s.SituationRecord.Location.RoadName
	if road == "" {
		road = s.SituationRecord.Location.RoadNumber
	}

	return db.TrafficEvent{
		ID:          s.ID,
		Type:        s.SituationRecord.Type,
		Severity:    s.Severity,
		Lat:         lat,
		Lon:         lon,
		RoadName:    road,
		Description: s.SituationRecord.Comment.Value,
		CreatedAt:   createdAt,
		IsEnded:     s.SituationRecord.Management.End,
	}
}

func SaveEnvelope(d *db.DB, envelope SoapEnvelope) {
	activeIDs := make([]string, 0)

	for _, sit := range envelope.Body.D2LogicalModel.PayloadPublication.Situations {
		event := MapSituationToEvent(sit)

		if event.IsEnded {
			err := d.GormDB.Where("id = ?", event.ID).Delete(&db.TrafficEvent{}).Error
			if err != nil {
				log.Printf("Erreur suppression event %s: %v", event.ID, err)
			}
			continue
		}

		activeIDs = append(activeIDs, event.ID)

		err := d.GormDB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"type", "severity", "lat", "lon", "road_name", "description"}),
		}).Create(&event).Error

		if err != nil {
			log.Printf("Erreur sauvegarde event %s: %v", event.ID, err)
		}
	}

	if len(activeIDs) > 0 {
		err := d.GormDB.Where("id NOT IN ?", activeIDs).Delete(&db.TrafficEvent{}).Error
		if err != nil {
			log.Printf("Erreur nettoyage anciens events: %v", err)
		}
	} else {
		err := d.GormDB.Where("1 = 1").Delete(&db.TrafficEvent{}).Error
		if err != nil {
			log.Printf("Erreur nettoyage anciens events: %v", err)
		}
	}
}

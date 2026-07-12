package trafic

import (
	"encoding/xml"
)

type SoapEnvelope struct {
	XMLName xml.Name `xml:"Envelope"`
	Body    struct {
		D2LogicalModel D2LogicalModel `xml:"d2LogicalModel"`
	} `xml:"Body"`
}

type D2LogicalModel struct {
	PayloadPublication PayloadPublication `xml:"payloadPublication"`
}

type PayloadPublication struct {
	Situations []Situation `xml:"situation"`
}

type Situation struct {
	ID              string          `xml:"id,attr"`
	Severity        string          `xml:"overallSeverity"`
	SituationRecord SituationRecord `xml:"situationRecord"`
}

type SituationRecord struct {
	Type         string           `xml:"type,attr"`
	CreationTime string           `xml:"situationRecordCreationTime"`
	Validity     Validity         `xml:"validity"`
	Impact       Impact           `xml:"impact"`
	Comment      CommentContainer `xml:"generalPublicComment"`
	Location     Location         `xml:"groupOfLocations"`
	Management   Management       `xml:"management"`
}

type Validity struct {
	StartTime string `xml:"validityTimeSpecification>overallStartTime"`
	EndTime   string `xml:"validityTimeSpecification>overallEndTime"`
}

type Impact struct {
	Type string `xml:"trafficConstrictionType"`
}

type CommentContainer struct {
	Value string `xml:"comment>values>value"`
}

type Location struct {
	Point struct {
		Latitude  float64 `xml:"latitude"`
		Longitude float64 `xml:"longitude"`
	} `xml:"tpegPointLocation>point>pointCoordinates"`
	PointDisplay struct {
		Latitude  float64 `xml:"latitude"`
		Longitude float64 `xml:"longitude"`
	} `xml:"locationForDisplay"`
	RoadName   string `xml:"pointAlongLinearElement>linearElement>roadName>values>value"`
	RoadNumber string `xml:"pointAlongLinearElement>linearElement>roadNumber"`
}

type Management struct {
	End bool `xml:"lifeCycleManagement>end"`
}

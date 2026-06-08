package models

type Coord struct {
	Lat string `json:"lat"`
	Lon string `json:"lon"`
}

type Administrativeregions struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Label string `json:"label"`
	Coord Coord `json:"coord"`
	Insee string `json:"insee"`
	ZipCode string `json:"zip_code"`
	Level float64 `json:"level"`
}

type Codes struct {
	Type string `json:"type"`
	Value string `json:"value"`
}

type Commercialmodes struct {
	Id string `json:"id"`
	Name string `json:"name"`
}

type Physicalmodes struct {
	Id string `json:"id"`
	Name string `json:"name"`
}

type Commercialmode struct {
	Id string `json:"id"`
	Name string `json:"name"`
}

type Network struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Links []interface{} `json:"links"`
}

type Lines struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
	Color string `json:"color"`
	CommercialMode Commercialmode `json:"commercial_mode"`
	PhysicalModes []Physicalmodes `json:"physical_modes"`
	Network Network `json:"network"`
	Links []interface{} `json:"links"`
	TextColor string `json:"text_color"`
}

type Stoparea struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Label string `json:"label"`
	Timezone string `json:"timezone"`
	Coord Coord `json:"coord"`
	AdministrativeRegions []Administrativeregions `json:"administrative_regions"`
	Codes []Codes `json:"codes"`
	StopPoints []interface{} `json:"stop_points"`
	Links []interface{} `json:"links"`
	CommercialModes []Commercialmodes `json:"commercial_modes"`
	PhysicalModes []Physicalmodes `json:"physical_modes"`
	Comment string `json:"comment"`
	Lines []Lines `json:"lines"`
}

type From struct {
	Id string `json:"id"`
	Name string `json:"name"`
	EmbeddedType string `json:"embedded_type"`
	Quality float64 `json:"quality"`
	StopArea Stoparea `json:"stop_area"`
}

type Address struct {
	Id string `json:"id"`
	Name string `json:"name"`
	HouseNumber float64 `json:"house_number"`
	Label string `json:"label"`
	Coord Coord `json:"coord"`
}

type Farezone struct {
	Name string `json:"name"`
}

type Stoppoint struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Label string `json:"label"`
	Coord Coord `json:"coord"`
	AdministrativeRegions []Administrativeregions `json:"administrative_regions"`
	Codes []Codes `json:"codes"`
	StopArea Stoparea `json:"stop_area"`
	Equipments []string `json:"equipments"`
	Links []interface{} `json:"links"`
	Address Address `json:"address"`
	FareZone Farezone `json:"fare_zone"`
}

type To struct {
	Id string `json:"id"`
	Name string `json:"name"`
	EmbeddedType string `json:"embedded_type"`
	Quality float64 `json:"quality"`
	StopPoint Stoppoint `json:"stop_point"`
}

type Properties struct {
	Length float64 `json:"length"`
}

type Geojson struct {
	Coordinates [][]float64 `json:"coordinates"`
	Properties []Properties `json:"properties"`
	Type string `json:"type"`
}

type Co2emission struct {
	Value float64 `json:"value"`
	Unit string `json:"unit"`
}

type Displayinformations struct {
	Direction string `json:"direction"`
	Code string `json:"code"`
	Network string `json:"network"`
	Links []interface{} `json:"links"`
	Color string `json:"color"`
	Name string `json:"name"`
	PhysicalMode string `json:"physical_mode"`
	CommercialMode string `json:"commercial_mode"`
	TextColor string `json:"text_color"`
	Equipments []interface{} `json:"equipments"`
	Description string `json:"description"`
}

type Sections struct {
	Id string `json:"id"`
	From From `json:"from"`
	To To `json:"to"`
	DepartureDateTime string `json:"departure_date_time"`
	ArrivalDateTime string `json:"arrival_date_time"`
	Duration float64 `json:"duration"`
	Type string `json:"type"`
	Geojson Geojson `json:"geojson"`
	Mode string `json:"mode"`
	DisplayInformations Displayinformations `json:"display_informations"`
	Co2Emission Co2emission `json:"co2_emission"`
	Links []interface{} `json:"links"`
}

type Durations struct {
	Total float64 `json:"total"`
	Walking float64 `json:"walking"`
	Bike float64 `json:"bike"`
	Car float64 `json:"car"`
	Taxi float64 `json:"taxi"`
	Ridesharing float64 `json:"ridesharing"`
}

type Distances struct {
	Walking float64 `json:"walking"`
	Bike float64 `json:"bike"`
	Car float64 `json:"car"`
	Taxi float64 `json:"taxi"`
	Ridesharing float64 `json:"ridesharing"`
}

type Links struct {
	Href string `json:"href"`
	Rel string `json:"rel"`
	Type string `json:"type"`
	Templated bool `json:"templated"`
}

type Total struct {
	Currency string `json:"currency"`
	Value string `json:"value"`
}

type Fare struct {
	Found bool `json:"found"`
	Links []Links `json:"links"`
	Total Total `json:"total"`
}

type Values struct {
	Nox float64 `json:"nox"`
	Pm float64 `json:"pm"`
}

type Airpollutants struct {
	Values Values `json:"values"`
	Unit string `json:"unit"`
}

type Activeperiods struct {
	Begin string `json:"begin"`
	End string `json:"end"`
}

type Weekpattern struct {
	Monday bool `json:"monday"`
	Tuesday bool `json:"tuesday"`
	Wednesday bool `json:"wednesday"`
	Thursday bool `json:"thursday"`
	Friday bool `json:"friday"`
	Saturday bool `json:"saturday"`
	Sunday bool `json:"sunday"`
}

type Calendars struct {
	ActivePeriods []Activeperiods `json:"active_periods"`
	WeekPattern Weekpattern `json:"week_pattern"`
}

type Criteriaranker struct {
	Asap float64 `json:"asap"`
	LessTransfers float64 `json:"less_transfers"`
	LessWalking float64 `json:"less_walking"`
	Reliability float64 `json:"reliability"`
}

type Journeys struct {
	Duration float64 `json:"duration"`
	NbTransfers float64 `json:"nb_transfers"`
	DepartureDateTime string `json:"departure_date_time"`
	ArrivalDateTime string `json:"arrival_date_time"`
	RequestedDateTime string `json:"requested_date_time"`
	Type string `json:"type"`
	Tags []string `json:"tags"`
	Sections []Sections `json:"sections"`
	Status string `json:"status"`
	Durations Durations `json:"durations"`
	Distances Distances `json:"distances"`
	Links []Links `json:"links"`
	Fare Fare `json:"fare"`
	AirPollutants Airpollutants `json:"air_pollutants"`
	Co2Emission Co2emission `json:"co2_emission"`
	Calendars []Calendars `json:"calendars"`
	CriteriaRanker Criteriaranker `json:"criteria_ranker"`
}

type Cardirectpath struct {
	AirPollutants Airpollutants `json:"air_pollutants"`
	Co2Emission Co2emission `json:"co2_emission"`
}

type Context struct {
	CarDirectPath Cardirectpath `json:"car_direct_path"`
	CurrentDatetime string `json:"current_datetime"`
	Timezone string `json:"timezone"`
}

type Feedpublishers struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Url string `json:"url"`
	License string `json:"license"`
}

type Terminus struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Label string `json:"label"`
	Timezone string `json:"timezone"`
	Coord Coord `json:"coord"`
	Codes []Codes `json:"codes"`
	StopPoints []interface{} `json:"stop_points"`
	Links []interface{} `json:"links"`
	CommercialModes []interface{} `json:"commercial_modes"`
	PhysicalModes []interface{} `json:"physical_modes"`
	Comment string `json:"comment"`
	Lines []interface{} `json:"lines"`
}

type Severity struct {
	Name string `json:"name"`
	Effect string `json:"effect"`
	Color string `json:"color"`
	Priority float64 `json:"priority"`
}

type Applicationperiods struct {
	Begin string `json:"begin"`
	End string `json:"end"`
}

type Channel struct {
	Id string `json:"id"`
	Name string `json:"name"`
	ContentType string `json:"content_type"`
	Types []string `json:"types"`
}

type Messages struct {
	Text string `json:"text"`
	Channel Channel `json:"channel"`
}

type Ptobject struct {
	Id string `json:"id"`
	Name string `json:"name"`
	EmbeddedType string `json:"embedded_type"`
	Quality float64 `json:"quality"`
	Network Network `json:"network"`
}

type Impactedobjects struct {
	PtObject Ptobject `json:"pt_object"`
}

type Publicationperiod struct {
	Begin string `json:"begin"`
	End string `json:"end"`
}

type Disruptions struct {
	Id string `json:"id"`
	Uri string `json:"uri"`
	DisruptionUri string `json:"disruption_uri"`
	ImpactId string `json:"impact_id"`
	DisruptionId string `json:"disruption_id"`
	Contributor string `json:"contributor"`
	Category string `json:"category"`
	Cause string `json:"cause"`
	Status string `json:"status"`
	Tags []string `json:"tags"`
	UpdatedAt string `json:"updated_at"`
	Severity Severity `json:"severity"`
	ApplicationPeriods []Applicationperiods `json:"application_periods"`
	Messages []Messages `json:"messages"`
	ImpactedObjects []Impactedobjects `json:"impacted_objects"`
	PublicationPeriod Publicationperiod `json:"publication_period"`
}

type Cost struct {
	Currency string `json:"currency"`
	Value string `json:"value"`
}

type Tickets struct {
	Id string `json:"id"`
	Name string `json:"name"`
	SourceId string `json:"source_id"`
	Links []Links `json:"links"`
	Cost Cost `json:"cost"`
	Comment string `json:"comment"`
	Found bool `json:"found"`
}

type Primresponsefull struct {
	Journeys []Journeys `json:"journeys"`
	Links []Links `json:"links"`
	Context Context `json:"context"`
	FeedPublishers []Feedpublishers `json:"feed_publishers"`
	Terminus []Terminus `json:"terminus"`
	Disruptions []Disruptions `json:"disruptions"`
	Tickets []Tickets `json:"tickets"`
	Notes []interface{} `json:"notes"`
	Exceptions []interface{} `json:"exceptions"`
}


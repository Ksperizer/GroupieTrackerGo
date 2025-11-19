package models

type Artist struct { 
	ID  		 int `json:"id"`
	Image 		 string `json:"image"`
	Name 		 string `json:"name"`
	Members 	 []string `json:"members"`
	CreationDate int `json:"creationDate"`
	Location 	 string `json:"location"`
	ConcertDates string `json:"concertDates"`
	Relations 	 string `json:"relations"`
}

// Locations struct to hold multiple Location entries
type Location struct {
	ID   	   int    `json:"id"`
	Location   []string `json:"location"` // List of locations as a single string
	Dates      string `json:"dates"`
}

// Locations struct to hold multiple Location entries
type Locations struct {
	Index []Location `json:"index"`
}

// Date struct to hold multiple Date entries
type Date struct {
	ID  	int    `json:"id"`
	Date 	string `json:"date"` // List of dates as a single string
}

type Relation struct {
	ID   		int    `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"` // Map of dates to list of locations
}

type Relations struct {
	Index  []Relations 	`json:"index"`
}

type APIIndex struct {
	Artists   string  `json:"artists"`
	Locations string  `json:"locations"`
	Dates     string  `json:"dates"`
	Relations string  `json:"relations"`
}

type ArtistComplete struct {
	Artist
	Locations []string `json:"locationsList"`
	DatesList []string `json:"datesList"`
	DatesLocations map[string][]string `json:"datesLocations"`
}
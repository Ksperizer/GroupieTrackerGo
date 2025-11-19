package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"groupie/internals/models"
)


const (
	BaseURL = "https://groupietrackers.herokuapp.com/api"
)

type APIClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewAPIClient() *APIClient {
	return &APIClient{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    BaseURL,
	}
}

// fetchData method recove data from api 
func (c *APIClient) fetchData(url string, target interface{}) error {
	resp, err:= c.httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("failed to fetch data from %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Error http: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("failed to unmarshal response body: %w", err)
	}

	return nil
}

// GetArtistById fetch artist by id
func (c *APIClient) GetArtistById(id int) (*models.Artist, error){
	var artist models.Artist
	url := fmt.Sprintf("%s/artists/%d", c.baseURL, id)

	if err := c.fetchData(url, &artist); err != nil {
		return nil, err
	}
	return &artist, nil
}

// GetAllLocations récupère toutes les locations
func (c *APIClient) GetAllLocations() (*models.Locations, error) {
	var locations models.Locations
	url := c.baseURL + "/locations"
	
	if err := c.fetchData(url, &locations); err != nil {
		return nil, err
	}

	return &locations, nil
}

// GetAllDates récupère toutes les dates
func (c *APIClient) GetAllDates() (*models.Date, error) {
	var dates models.Date
	url := c.baseURL + "/dates"
	
	if err := c.fetchData(url, &dates); err != nil {
		return nil, err
	}

	return &dates, nil
}

// GetAllRelations récupère toutes les relations
func (c *APIClient) GetAllRelations() (*models.Relations, error) {
	var relations models.Relations
	url := c.baseURL + "/relation"
	
	if err := c.fetchData(url, &relations); err != nil {
		return nil, err
	}

	return &relations, nil
}

// GetArtistComplete récupère toutes les infos d'un artiste
func (c *APIClient) GetArtistComplete(id int) (*models.ArtistComplete, error) {
	// Récupérer l'artiste
	artist, err := c.GetArtistByID(id)
	if err != nil {
		return nil, err
	}

	// Récupérer les relations pour cet artiste
	relations, err := c.GetAllRelations()
	if err != nil {
		return nil, err
	}

	// Trouver la relation correspondante
	var artistRelation *models.Relation
	for _, rel := range relations.Index {
		if rel.ID == id {
			artistRelation = &rel
			break
		}
	}

	if artistRelation == nil {
		return nil, fmt.Errorf("relation non trouvée pour l'artiste %d", id)
	}

	// Construire l'objet complet
	complete := &models.ArtistComplete{
		Artist:         *artist,
		DatesLocations: artistRelation.DatesLocations,
	}

	// Extraire les locations et dates
	for location, dates := range artistRelation.DatesLocations {
		complete.LocationsList = append(complete.LocationsList, location)
		complete.DatesList = append(complete.DatesList, dates...)
	}

	return complete, nil
}

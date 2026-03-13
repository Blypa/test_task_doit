package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const otmBaseURL = "https://api.opentripmap.com/0.1/en/places"

type OpenTripMapService struct {
	apiKey string
	client *http.Client
}

type GeonameResult struct {
	Name    string  `json:"name"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Country string  `json:"country"`
}

type Place struct {
	XID   string  `json:"xid"`
	Name  string  `json:"name"`
	Rate  float64 `json:"rate"`
	Dist  float64 `json:"dist"`
	Kinds string  `json:"kinds"`
}

func NewOpenTripMapService(apiKey string) *OpenTripMapService {
	return &OpenTripMapService{apiKey: apiKey, client: &http.Client{}}
}

func (s *OpenTripMapService) GetGeoname(ctx context.Context, name string) (*GeonameResult, error) {
	u := fmt.Sprintf("%s/geoname?name=%s&apikey=%s", otmBaseURL, url.QueryEscape(name), s.apiKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GeonameResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *OpenTripMapService) GetPlaces(ctx context.Context, lat, lon float64, radius int, kinds string) ([]Place, error) {
	u := fmt.Sprintf(
		"%s/radius?radius=%d&lon=%f&lat=%f&kinds=%s&rate=2&limit=10&format=json&apikey=%s",
		otmBaseURL, radius, lon, lat, url.QueryEscape(kinds), s.apiKey,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var places []Place
	if err := json.NewDecoder(resp.Body).Decode(&places); err != nil {
		return nil, err
	}
	return places, nil
}

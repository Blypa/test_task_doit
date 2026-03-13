package models

import "time"

type Session struct {
	ID              string         `json:"id"`
	CreatedAt       time.Time      `json:"created_at"`
	UserInput       string         `json:"user_input"`
	ExtractedParams *TravelParams  `json:"extracted_params"`
	LocationCalls   []LocationCall `json:"location_calls"`
	FinalResponse   string         `json:"final_response"`
	Stats           Stats          `json:"stats"`
}

type Stats struct {
	ResponseTimeMs int64 `json:"response_time_ms"`
	InputTokens    int   `json:"input_tokens"`
	OutputTokens   int   `json:"output_tokens"`
	OTMRequests    int   `json:"otm_requests"`
}

type TravelParams struct {
	Destinations   []string `json:"destinations"`
	Kinds          string   `json:"kinds"`
	Month          string   `json:"month"`
	BudgetEUR      float64  `json:"budget_eur"`
	FamilyFriendly bool     `json:"family_friendly"`
}

type LocationCall struct {
	Destination string      `json:"destination"`
	GeonameReq  string      `json:"geoname_query"`
	GeonameResp *GeonameRec `json:"geoname_response"`
	PlacesReq   PlacesReq   `json:"places_query"`
	PlacesResp  []PlaceRec  `json:"places_response"`
}

type GeonameRec struct {
	Name    string  `json:"name"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

type PlacesReq struct {
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
	Radius int     `json:"radius"`
	Kinds  string  `json:"kinds"`
}

type PlaceRec struct {
	XID   string  `json:"xid"`
	Name  string  `json:"name"`
	Kinds string  `json:"kinds"`
	Rate  float64 `json:"rate"`
	Dist  float64 `json:"dist"`
}

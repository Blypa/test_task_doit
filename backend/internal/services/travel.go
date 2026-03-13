package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/amazinum/test_task_doit/internal/models"
	"github.com/amazinum/test_task_doit/internal/storage"
)

type TravelService struct {
	openai  *OpenAIService
	tripmap *OpenTripMapService
	store   *storage.Store
}

type destinationData struct {
	Name   string
	Geo    GeonameResult
	Places []Place
}

func NewTravelService(openai *OpenAIService, tripmap *OpenTripMapService, store *storage.Store) *TravelService {
	return &TravelService{openai: openai, tripmap: tripmap, store: store}
}

func (s *TravelService) GetRecommendations(ctx context.Context, userInput string) (string, error) {
	start := time.Now()

	session := &models.Session{
		ID:        storage.NewID(),
		CreatedAt: start,
		UserInput: userInput,
	}

	params, inputTokens, outputTokens, err := s.extractParams(ctx, userInput)
	if err != nil {
		return "", fmt.Errorf("extracting params: %w", err)
	}
	session.ExtractedParams = params
	session.Stats.InputTokens += inputTokens
	session.Stats.OutputTokens += outputTokens
	log.Printf("session %s: extracted params %+v", session.ID, params)

	destinations, locationCalls, otmRequests := s.fetchDestinationData(ctx, params)
	session.LocationCalls = locationCalls
	session.Stats.OTMRequests = otmRequests

	reply, inputTokens2, outputTokens2, err := s.generateRecommendations(ctx, userInput, destinations)
	if err != nil {
		return "", err
	}
	session.FinalResponse = reply
	session.Stats.InputTokens += inputTokens2
	session.Stats.OutputTokens += outputTokens2
	session.Stats.ResponseTimeMs = time.Since(start).Milliseconds()

	s.store.Save(session)
	log.Printf("session %s saved (resp: %dms, tokens in/out: %d/%d, otm: %d)",
		session.ID, session.Stats.ResponseTimeMs,
		session.Stats.InputTokens, session.Stats.OutputTokens,
		session.Stats.OTMRequests)

	return reply, nil
}

func (s *TravelService) extractParams(ctx context.Context, userInput string) (*models.TravelParams, int, int, error) {
	system := `You are a travel planning assistant. Extract travel preferences from the user message and respond ONLY with a valid JSON object using this exact schema:
{
  "destinations": ["City, Country"],
  "kinds": "kinds_comma_separated",
  "month": "month name",
  "budget_eur": 2000,
  "family_friendly": true
}
Rules:
- destinations: 3-5 specific cities that best match the request
- kinds: comma-separated subset of: beaches,natural,amusements,cultural,historic,interesting_places,sport,foods
  Pick 3-5 most relevant kinds based on the preferences.
- Respond with raw JSON only, no markdown, no explanation.`

	messages := []Message{
		{Role: "system", Content: system},
		{Role: "user", Content: userInput},
	}

	res, err := s.openai.Complete(ctx, messages)
	if err != nil {
		return nil, 0, 0, err
	}

	raw := strings.TrimSpace(res.Content)
	if i := strings.Index(raw, "{"); i != -1 {
		raw = raw[i:]
	}
	if i := strings.LastIndex(raw, "}"); i != -1 {
		raw = raw[:i+1]
	}

	var params models.TravelParams
	if err := json.Unmarshal([]byte(raw), &params); err != nil {
		return nil, 0, 0, fmt.Errorf("parsing JSON: %w (raw: %s)", err, raw)
	}
	return &params, res.InputTokens, res.OutputTokens, nil
}

func (s *TravelService) fetchDestinationData(ctx context.Context, params *models.TravelParams) ([]destinationData, []models.LocationCall, int) {
	var results []destinationData
	var calls []models.LocationCall
	otmRequests := 0

	const radius = 15000

	for _, dest := range params.Destinations {
		call := models.LocationCall{
			Destination: dest,
			GeonameReq:  dest,
			PlacesReq: models.PlacesReq{
				Radius: radius,
				Kinds:  params.Kinds,
			},
		}

		geo, err := s.tripmap.GetGeoname(ctx, dest)
		otmRequests++
		if err != nil {
			log.Printf("geoname failed for %q: %v", dest, err)
			calls = append(calls, call)
			continue
		}
		if geo.Name == "" {
			log.Printf("no geoname result for %q", dest)
			calls = append(calls, call)
			continue
		}

		call.GeonameResp = &models.GeonameRec{
			Name:    geo.Name,
			Country: geo.Country,
			Lat:     geo.Lat,
			Lon:     geo.Lon,
		}
		call.PlacesReq.Lat = geo.Lat
		call.PlacesReq.Lon = geo.Lon

		places, err := s.tripmap.GetPlaces(ctx, geo.Lat, geo.Lon, radius, params.Kinds)
		otmRequests++
		if err != nil {
			log.Printf("places failed for %q: %v", dest, err)
		}

		for _, p := range places {
			call.PlacesResp = append(call.PlacesResp, models.PlaceRec{
				XID:   p.XID,
				Name:  p.Name,
				Kinds: p.Kinds,
				Rate:  p.Rate,
				Dist:  p.Dist,
			})
		}

		calls = append(calls, call)
		results = append(results, destinationData{
			Name:   dest,
			Geo:    *geo,
			Places: places,
		})
	}

	return results, calls, otmRequests
}

func (s *TravelService) generateRecommendations(ctx context.Context, userInput string, destinations []destinationData) (string, int, int, error) {
	var sb strings.Builder
	sb.WriteString("Destination data retrieved from OpenTripMap:\n\n")

	for _, d := range destinations {
		sb.WriteString(fmt.Sprintf("### %s, %s (lat: %.4f, lon: %.4f)\n", d.Geo.Name, d.Geo.Country, d.Geo.Lat, d.Geo.Lon))
		sb.WriteString("Notable places nearby:\n")
		count := 0
		for _, p := range d.Places {
			if p.Name == "" {
				continue
			}
			sb.WriteString(fmt.Sprintf("  - %s [%s]\n", p.Name, p.Kinds))
			count++
			if count >= 8 {
				break
			}
		}
		sb.WriteString("\n")
	}

	system := `You are an expert travel advisor. Using the destination data below, write detailed and friendly travel recommendations tailored to the user's preferences. For each destination include:
- Why it suits the user's preferences
- Highlights and notable places to visit (reference real places from the data)
- Best activities for their travel month
- Budget tips relative to their stated budget
- Family-friendliness notes if travelling with kids

Format with clear markdown headings for each destination. Be specific and actionable.

### STRICT GROUNDING RULES — these override everything else:

1. Zero Outside Knowledge: You are strictly forbidden from naming specific beaches, hotels, restaurants, or attractions that are not explicitly listed in the provided OpenTripMap data. Every named place must appear verbatim in the data above.

2. Acknowledge Data Gaps: If the user asks for beaches but the OpenTripMap data only contains historic sites or other categories, you must say something like "Based on the available data, here are the top sites near the coast..." — do NOT invent beach names or any other attraction to fill the gap.

3. No Made-Up Metrics: Do not state specific temperatures, flight prices, hotel rates, or any other numeric fact unless it is explicitly present in the context data. Use general terms such as "warm weather in September", "budget-friendly", or "relatively affordable" instead.

4. If in doubt, leave it out: When you are uncertain whether a fact is supported by the provided data, omit it entirely rather than guessing.`

	messages := []Message{
		{Role: "system", Content: system},
		{Role: "user", Content: fmt.Sprintf("User preferences: %s\n\n%s", userInput, sb.String())},
	}

	res, err := s.openai.Complete(ctx, messages)
	if err != nil {
		return "", 0, 0, err
	}
	return res.Content, res.InputTokens, res.OutputTokens, nil
}

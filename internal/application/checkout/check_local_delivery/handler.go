package check_local_delivery

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const earthRadiusMiles = 3958.7613

type Handler struct {
	client *http.Client
}

func NewHandler(client *http.Client) *Handler {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &Handler{client: client}
}

func (h *Handler) Handle(ctx context.Context, query *Query) (Result, error) {
	address := strings.TrimSpace(query.Address)
	if address == "" {
		return Result{}, fmt.Errorf("address is required")
	}
	originLatitude, err := envFloat("LOCAL_DELIVERY_ORIGIN_LATITUDE")
	if err != nil {
		return unavailableResult(), nil
	}
	originLongitude, err := envFloat("LOCAL_DELIVERY_ORIGIN_LONGITUDE")
	if err != nil {
		return unavailableResult(), nil
	}
	radius, err := envFloat("LOCAL_DELIVERY_RADIUS_MILES")
	if err != nil || radius < 0 {
		radius = 10
	}

	coordinates, err := geocode(ctx, h.client, address)
	if err != nil || coordinates == nil {
		return unavailableResult(), nil
	}
	distance := haversineMiles(originLatitude, originLongitude, coordinates.latitude, coordinates.longitude)
	rounded := math.Round(distance*10) / 10
	eligible := distance <= radius
	message := fmt.Sprintf(
		"You are about %.1f miles away, which is outside our %.1f-mile local delivery area. Standard shipping will apply.",
		rounded,
		radius,
	)
	if eligible {
		message = fmt.Sprintf(
			"You're about %.1f miles away - free local hand delivery is available!",
			rounded,
		)
	}
	return Result{
		Eligible:      eligible,
		DistanceMiles: &rounded,
		Message:       message,
	}, nil
}

type coordinates struct {
	latitude  float64
	longitude float64
}

func geocode(ctx context.Context, client *http.Client, address string) (*coordinates, error) {
	endpoint := "https://geocoding.geo.census.gov/geocoder/locations/onelineaddress" +
		"?address=" + url.QueryEscape(address) +
		"&benchmark=Public_AR_Current&format=json"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("Census geocoder returned %d", response.StatusCode)
	}

	var payload struct {
		Result struct {
			AddressMatches []struct {
				Coordinates struct {
					X float64 `json:"x"`
					Y float64 `json:"y"`
				} `json:"coordinates"`
			} `json:"addressMatches"`
		} `json:"result"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if len(payload.Result.AddressMatches) == 0 {
		return nil, nil
	}
	match := payload.Result.AddressMatches[0].Coordinates
	return &coordinates{latitude: match.Y, longitude: match.X}, nil
}

func unavailableResult() Result {
	return Result{
		Eligible: false,
		Message:  "We couldn't verify that address, so local delivery isn't available. Standard shipping will apply.",
	}
}

func envFloat(name string) (float64, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return 0, fmt.Errorf("%s is not configured", name)
	}
	return strconv.ParseFloat(value, 64)
}

func haversineMiles(lat1, lon1, lat2, lon2 float64) float64 {
	dLatitude := (lat2 - lat1) * math.Pi / 180
	dLongitude := (lon2 - lon1) * math.Pi / 180
	lat1Radians := lat1 * math.Pi / 180
	lat2Radians := lat2 * math.Pi / 180
	a := math.Sin(dLatitude/2)*math.Sin(dLatitude/2) +
		math.Cos(lat1Radians)*math.Cos(lat2Radians)*
			math.Sin(dLongitude/2)*math.Sin(dLongitude/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusMiles * c
}

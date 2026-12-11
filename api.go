package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const ldbwsBase = "https://api1.raildata.org.uk/1010-live-departure-board-dep1_2/LDBWS/api/20220120/GetDepBoardWithDetails/"

// servicePoint is a location reference (origin/destination/calling point).
type servicePoint struct {
	LocationName string `json:"locationName"`
	CRS          string `json:"crs"`
	ST           string `json:"st"` // scheduled time at this calling point
	ET           string `json:"et"` // estimated time at this calling point
}

type callingPointList struct {
	CallingPoint []servicePoint `json:"callingPoint"`
}

type trainService struct {
	STD                     string             `json:"std"`
	ETD                     string             `json:"etd"`
	Platform                string             `json:"platform"`
	Operator                string             `json:"operator"`
	Cancelled               bool               `json:"isCancelled"`
	Origin                  []servicePoint     `json:"origin"`
	Destination             []servicePoint     `json:"destination"`
	SubsequentCallingPoints []callingPointList `json:"subsequentCallingPoints"`
}

type nrccMessage struct {
	Value string `json:"value"`
}

type departureBoard struct {
	GeneratedAt        string         `json:"generatedAt"`
	LocationName       string         `json:"locationName"`
	CRS                string         `json:"crs"`
	FilterLocationName string         `json:"filterLocationName"`
	TrainServices      []trainService `json:"trainServices"`
	NrccMessages       []nrccMessage  `json:"nrccMessages"`
}

// arrivalAt returns the scheduled and estimated time this service reaches the
// given destination CRS, searching its subsequent calling points.
func (s trainService) arrivalAt(destCRS string) (sched, est string) {
	for _, list := range s.SubsequentCallingPoints {
		for _, cp := range list.CallingPoint {
			if cp.CRS == destCRS {
				return cp.ST, cp.ET
			}
		}
	}
	return "", ""
}

func destName(s trainService) string {
	if len(s.Destination) > 0 {
		return s.Destination[0].LocationName
	}
	return "?"
}

// fetchBoard retrieves the departure board for source filtered to dest.
func fetchBoard(ctx context.Context, apiKey, source, dest string) (*departureBoard, error) {
	u := ldbwsBase + url.PathEscape(source)
	q := url.Values{}
	q.Set("numRows", "10")
	if dest != "" {
		q.Set("filterCrs", dest)
		q.Set("filterType", "to")
	}
	u += "?" + q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-apikey", apiKey)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		msg := string(body)
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return nil, fmt.Errorf("API returned %s: %s", resp.Status, msg)
	}

	var board departureBoard
	if err := json.Unmarshal(body, &board); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	return &board, nil
}

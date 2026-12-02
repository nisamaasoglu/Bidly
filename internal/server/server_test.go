package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nisamaasoglu/bidly/internal/campaign"
	"github.com/nisamaasoglu/bidly/internal/openrtb"
)

func newTestServer() http.Handler {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(campaign.NewStore(campaign.Default()), log).Routes()
}

func post(t *testing.T, h http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/bid", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestBidPicksHighestMatchingCampaign(t *testing.T) {
	rec := post(t, newTestServer(), `{"id":"r1","imp":[{"id":"1","bidfloor":1.0}],"device":{"os":"android","geo":{"country":"TUR"}}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var resp openrtb.BidResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	bid := resp.SeatBid[0].Bid[0]
	if bid.AdID != "cmp-tr-android" || bid.Price != 1.80 {
		t.Fatalf("got %s at %.2f, want cmp-tr-android at 1.80", bid.AdID, bid.Price)
	}
}

func TestBidMultipleImpressions(t *testing.T) {
	rec := post(t, newTestServer(), `{"id":"r2","imp":[{"id":"a"},{"id":"b","bidfloor":5}],"device":{"os":"ios","geo":{"country":"DEU"}}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var resp openrtb.BidResponse
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	if got := len(resp.SeatBid[0].Bid); got != 1 {
		t.Fatalf("bids = %d, want 1", got)
	}
}

func TestNoBidWhenFloorTooHigh(t *testing.T) {
	rec := post(t, newTestServer(), `{"id":"r3","imp":[{"id":"1","bidfloor":10}]}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
}

func TestBadRequests(t *testing.T) {
	cases := map[string]string{
		"malformed": `{"id":`,
		"no id":     `{"imp":[{"id":"1"}]}`,
		"no imp":    `{"id":"r4"}`,
	}
	h := newTestServer()
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if rec := post(t, h, body); rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
		})
	}
}

func TestDeadline(t *testing.T) {
	cases := []struct {
		tmax int
		want time.Duration
	}{
		{0, 90 * time.Millisecond},
		{200, 190 * time.Millisecond},
		{5, 5 * time.Millisecond},
	}
	for _, c := range cases {
		if got := deadline(c.tmax); got != c.want {
			t.Errorf("deadline(%d) = %v, want %v", c.tmax, got, c.want)
		}
	}
}

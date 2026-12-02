package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nisamaasoglu/bidly/internal/campaign"
	"github.com/nisamaasoglu/bidly/internal/openrtb"
)

const (
	maxBodyBytes   = 64 << 10
	defaultTMax    = 100 * time.Millisecond
	networkReserve = 10 * time.Millisecond
)

func deadline(tmaxMs int) time.Duration {
	d := defaultTMax
	if tmaxMs > 0 {
		d = time.Duration(tmaxMs) * time.Millisecond
	}
	if d > networkReserve {
		d -= networkReserve
	}
	return d
}

type Server struct {
	store   *campaign.Store
	log     *slog.Logger
	counter atomic.Uint64
}

func New(store *campaign.Store, log *slog.Logger) *Server {
	return &Server{store: store, log: log}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /bid", s.handleBid)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}

func (s *Server) handleBid(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var req openrtb.BidRequest
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid bid request", http.StatusBadRequest)
		return
	}
	if req.ID == "" || len(req.Imp) == 0 {
		http.Error(w, "id and at least one imp are required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), deadline(req.TMax))
	defer cancel()

	bids, err := s.evaluate(ctx, &req)
	if err != nil {
		s.log.Warn("deadline exceeded", "request_id", req.ID, "tmax", req.TMax)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if len(bids) == 0 {
		s.log.Info("no bid", "request_id", req.ID)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	resp := openrtb.BidResponse{
		ID:      req.ID,
		SeatBid: []openrtb.SeatBid{{Bid: bids, Seat: "bidly"}},
		Cur:     "USD",
	}
	s.log.Info("bid", "request_id", req.ID, "bids", len(bids))
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) evaluate(ctx context.Context, req *openrtb.BidRequest) ([]openrtb.Bid, error) {
	results := make([]*openrtb.Bid, len(req.Imp))
	var wg sync.WaitGroup
	for i, imp := range req.Imp {
		wg.Add(1)
		go func(i int, imp openrtb.Imp) {
			defer wg.Done()
			c, ok := s.store.Best(req, imp.BidFloor)
			if !ok {
				return
			}
			n := s.counter.Add(1)
			results[i] = &openrtb.Bid{
				ID:    fmt.Sprintf("%s-%d", req.ID, n),
				ImpID: imp.ID,
				Price: c.MaxCPM,
				AdID:  c.ID,
				CrID:  c.CreativeID,
				AdM:   c.AdMarkup,
			}
		}(i, imp)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-done:
	}

	var bids []openrtb.Bid
	for _, b := range results {
		if b != nil {
			bids = append(bids, *b)
		}
	}
	return bids, nil
}

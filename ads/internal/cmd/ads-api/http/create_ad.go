package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
)

type createAdBody struct {
	Title string   `json:"title"`
	Price *float64 `json:"price,omitempty"`
	// PriceCents is deprecated: clients should send Price.
	PriceCents int64  `json:"price_cents,omitempty"`
	PhotoURL   string `json:"photo_url"`
}

type createAdResponse struct {
	ID int64 `json:"id"`
}

// cents returns the price of the ad in cents, whichever field the client sent.
func (b createAdBody) cents() (int64, error) {
	if b.Price == nil {
		return b.PriceCents, nil
	}

	cents, err := priceToCents(*b.Price)
	if err != nil {
		return 0, err
	}

	if b.PriceCents != 0 && b.PriceCents != cents {
		return 0, errPriceMismatch
	}

	return cents, nil
}

// handlerCreateAd serves POST /ads.
func handlerCreateAd(createAd usecase.CreateAdFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		var body createAdBody
		if err := decodeBody(r, &body); err != nil {
			rw.WriteHeader(http.StatusBadRequest)
			return
		}

		priceCents, err := body.cents()
		if err != nil {
			rw.WriteHeader(http.StatusBadRequest)
			return
		}

		adID, err := createAd(r.Context(), usecase.CreateAdRequest{
			Title:      body.Title,
			PriceCents: priceCents,
			PhotoURL:   body.PhotoURL,
			OwnerID:    middleware.UserIDFromRequest(r),
		})
		if err != nil {
			if errors.Is(err, usecase.ErrQuotaExceeded) {
				rw.WriteHeader(http.StatusTooManyRequests)
			} else {
				rw.WriteHeader(http.StatusInternalServerError)
			}

			return
		}

		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(rw).Encode(createAdResponse{ID: int64(adID)})
	}
}

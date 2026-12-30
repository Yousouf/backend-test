package usecase

import (
	"context"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

type (
	// ImportAdsFunc creates all the given ads, or none of them when one fails. Identifiers are returned in the order of the requests.
	ImportAdsFunc func(ctx context.Context, reqs []CreateAdRequest) ([]domain.AdID, error)

	importAds struct {
		adDAO adsdao.DAO
	}
)

// NewImportAdsFunc returns an ImportAdsFunc backed by the given DAO.
func NewImportAdsFunc(adDAO adsdao.DAO) ImportAdsFunc {
	return importAds{adDAO: adDAO}.importAds
}

func (uc importAds) importAds(ctx context.Context, reqs []CreateAdRequest) ([]domain.AdID, error) {
	if len(reqs) == 0 {
		return nil, nil
	}

	tx, err := uc.adDAO.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to start import: %w", err)
	}
	// Does nothing once the transaction is committed.
	defer func() { _ = tx.Rollback() }()

	ids := make([]domain.AdID, 0, len(reqs))

	for i, req := range reqs {
		adID, err := tx.CreateAd(ctx, adsdao.CreateAdRequest{
			Title:      req.Title,
			PriceCents: req.PriceCents,
			PhotoURL:   req.PhotoURL,
			OwnerID:    req.OwnerID,
		})
		if err != nil {
			return nil, fmt.Errorf("unable to import ad at index %d: %w", i, err)
		}

		ids = append(ids, adID)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("unable to commit import: %w", err)
	}

	return ids, nil
}

package usecase

import (
	"context"
	"errors"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// ErrNotOwner is returned when a user tries to modify an ad that belongs to someone else.
var ErrNotOwner = errors.New("ad belongs to another user")

type (
	// DeleteAdFunc deletes an ad. It fails with dao.ErrNotFound when no ad matches the identifier, and with ErrNotOwner when the ad belongs to another user.
	DeleteAdFunc func(ctx context.Context, req DeleteAdRequest) error

	// DeleteAdRequest describes the ad to delete. UserID is the authenticated user.
	DeleteAdRequest struct {
		ID     domain.AdID
		UserID domain.UserID
	}

	deleteAd struct {
		adDAO adsdao.DAO
	}
)

// NewDeleteAdFunc returns a DeleteAdFunc backed by the given DAO.
func NewDeleteAdFunc(adDAO adsdao.DAO) DeleteAdFunc {
	return deleteAd{adDAO: adDAO}.deleteAd
}

// deleteAd needs no transaction: the owner of an ad never changes, and an ad deleted concurrently between both calls yields dao.ErrNotFound.
func (uc deleteAd) deleteAd(ctx context.Context, req DeleteAdRequest) error {
	ad, err := uc.adDAO.GetAdByID(ctx, req.ID)
	if err != nil {
		return fmt.Errorf("unable to get ad %s: %w", req.ID, err)
	}

	if ad.UserID != req.UserID {
		return fmt.Errorf("unable to delete ad %s: %w", req.ID, ErrNotOwner)
	}

	if err := uc.adDAO.DeleteAd(ctx, req.ID); err != nil {
		return fmt.Errorf("unable to delete ad %s: %w", req.ID, err)
	}

	return nil
}

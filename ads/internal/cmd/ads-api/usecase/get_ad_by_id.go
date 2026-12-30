package usecase

import (
	"context"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
)

type (
	// GetAdByIDFunc returns a single ad with the name of its owner. It fails with dao.ErrNotFound when no ad matches the identifier.
	GetAdByIDFunc func(ctx context.Context, id domain.AdID) (GetAdByIDResult, error)

	// GetAdByIDResult is an ad enriched with data from the user service. Username is empty when the user service could not provide it.
	GetAdByIDResult struct {
		Ad       domain.Ad
		Username string
	}

	getAdByID struct {
		adDAO      adsdao.DAO
		userClient usersclient.UserClient
	}
)

// NewGetAdByIDFunc returns a GetAdByIDFunc backed by the given DAO and user client.
func NewGetAdByIDFunc(adDAO adsdao.DAO, userClient usersclient.UserClient) GetAdByIDFunc {
	return getAdByID{adDAO: adDAO, userClient: userClient}.getAdByID
}

func (uc getAdByID) getAdByID(ctx context.Context, id domain.AdID) (GetAdByIDResult, error) {
	ad, err := uc.adDAO.GetAdByID(ctx, id)
	if err != nil {
		return GetAdByIDResult{}, fmt.Errorf("unable to get ad %s: %w", id, err)
	}

	// The username is secondary information: an ad must stay readable when the user service is down.
	user, err := uc.userClient.GetUserByID(ctx, ad.UserID)
	if err != nil {
		return GetAdByIDResult{Ad: ad}, nil
	}

	return GetAdByIDResult{Ad: ad, Username: user.Nickname}, nil
}

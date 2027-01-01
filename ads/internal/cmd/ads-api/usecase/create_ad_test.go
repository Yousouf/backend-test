package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	mockdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/mock"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestCreateAd(t *testing.T) {
	ctx := context.Background()
	owner := domain.UserID("user-1")
	req := usecase.CreateAdRequest{Title: "bike", PriceCents: 5000, PhotoURL: "https://example.com/bike.jpg", OwnerID: owner}
	daoReq := adsdao.CreateAdRequest{Title: "bike", PriceCents: 5000, PhotoURL: "https://example.com/bike.jpg", OwnerID: owner}
	dbErr := errors.New("db down")

	t.Run("creates the ad when the quota is not reached", func(t *testing.T) {
		m := mockdao.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("CountRecentPublications", ctx, owner, 24*time.Hour).Return(4, nil)
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(7), nil)
		m.On("RecordPublication", ctx, owner).Return(nil).Once()
		m.On("Commit").Return(nil).Once()
		m.On("Rollback").Return(nil)

		got, err := usecase.NewCreateAdFunc(m)(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, domain.AdID(7), got)
	})

	t.Run("rejects the ad when the quota is reached", func(t *testing.T) {
		m := mockdao.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("CountRecentPublications", ctx, owner, 24*time.Hour).Return(5, nil)
		m.On("Rollback").Return(nil)

		_, err := usecase.NewCreateAdFunc(m)(ctx, req)

		assert.ErrorIs(t, err, usecase.ErrQuotaExceeded)
		m.AssertNotCalled(t, "CreateAd", mock.Anything, mock.Anything)
	})

	t.Run("error when the transaction cannot start", func(t *testing.T) {
		m := mockdao.New(t)
		m.On("Begin", ctx).Return(dbErr)

		_, err := usecase.NewCreateAdFunc(m)(ctx, req)

		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("error when the quota cannot be checked", func(t *testing.T) {
		m := mockdao.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("CountRecentPublications", ctx, owner, 24*time.Hour).Return(0, dbErr)
		m.On("Rollback").Return(nil)

		_, err := usecase.NewCreateAdFunc(m)(ctx, req)

		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("does not use the quota when the creation fails", func(t *testing.T) {
		m := mockdao.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("CountRecentPublications", ctx, owner, 24*time.Hour).Return(0, nil)
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(0), adsdao.ErrUnknownOwner)
		m.On("Rollback").Return(nil).Once()

		_, err := usecase.NewCreateAdFunc(m)(ctx, req)

		assert.ErrorIs(t, err, adsdao.ErrUnknownOwner)
		m.AssertNotCalled(t, "Commit")
	})

	t.Run("creates nothing when the publication cannot be recorded", func(t *testing.T) {
		m := mockdao.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("CountRecentPublications", ctx, owner, 24*time.Hour).Return(0, nil)
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(7), nil)
		m.On("RecordPublication", ctx, owner).Return(dbErr)
		m.On("Rollback").Return(nil).Once()

		_, err := usecase.NewCreateAdFunc(m)(ctx, req)

		assert.ErrorIs(t, err, dbErr)
		m.AssertNotCalled(t, "Commit")
	})

	t.Run("error when the commit fails", func(t *testing.T) {
		m := mockdao.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("CountRecentPublications", ctx, owner, 24*time.Hour).Return(0, nil)
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(7), nil)
		m.On("RecordPublication", ctx, owner).Return(nil)
		m.On("Commit").Return(dbErr)
		m.On("Rollback").Return(nil)

		_, err := usecase.NewCreateAdFunc(m)(ctx, req)

		assert.ErrorIs(t, err, dbErr)
	})
}

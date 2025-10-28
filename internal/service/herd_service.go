package service

import (
	"context"
	"equi_genea_herd_service/internal/db"
	"equi_genea_herd_service/internal/models"
	"equi_genea_herd_service/internal/pgutil"
	"fmt"

	"github.com/google/uuid"
)

type HerdService struct {
	queries *db.Queries
}

func NewHerdService(queries *db.Queries) *HerdService {
	return &HerdService{queries: queries}
}

func (s *HerdService) CreateHerd(ctx context.Context, name string, accountID string, description *string) (*models.Herd, error) {
	herdID := pgutil.UUIDToPgUUID(uuid.New())
	parsedAccountUUID, err := uuid.Parse(accountID)
	if err != nil {
		return nil, fmt.Errorf("invalid accountID: %w", err)
	}
	pgAccountID := pgutil.UUIDToPgUUID(parsedAccountUUID)

	dbHerd, err := s.queries.CreateHerd(ctx, db.CreateHerdParams{
		ID:          *herdID,
		Name:        name,
		Description: *pgutil.StringPtrToPgText(description),
		AccountID:   *pgAccountID,
	})
	if err != nil {
		return nil, err
	}

	herd := models.Herd{}

	herd.LoadFromDB(&dbHerd)

	return &herd, nil
}

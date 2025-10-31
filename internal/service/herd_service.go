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

func (s *HerdService) GetHerdByID(ctx context.Context, id uuid.UUID) (*models.Herd, error) {
	dbHerd, err := s.queries.GetHerdByID(ctx, *pgutil.UUIDToPgUUID(id))
	if err != nil {
		return nil, err
	}

	herd := &models.Herd{}

	herd.LoadFromDB(&dbHerd)

	return herd, nil
}

func (s *HerdService) GetHerdList(ctx context.Context, limit, page int32, search, accountID string) (herds []*models.Herd, totalCount int32, err error) {
	parsedAccountUUID, err := uuid.Parse(accountID)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid accountID: %w", err)
	}
	pgAccountID := pgutil.UUIDToPgUUID(parsedAccountUUID)

	offset := (page - 1) * limit

	dbHerds, err := s.queries.ListHerds(ctx, db.ListHerdsParams{
		AccountID: *pgAccountID,
		Limit:     limit,
		Offset:    offset,
		Search:    search,
	})
	if err != nil {
		return nil, 0, err
	}

	totalCount64, err := s.queries.CountHerds(ctx, db.CountHerdsParams{
		AccountID: *pgAccountID,
		Search:    search,
	})
	if err != nil {
		return nil, 0, err
	}

	totalCount = int32(totalCount64)

	var herd *models.Herd

	herds = make([]*models.Herd, len(dbHerds))
	for i, dbHerd := range dbHerds {
		herd = &models.Herd{}
		herd.LoadFromDB(&dbHerd)
		herds[i] = herd
	}

	return herds, totalCount, nil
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

package models

import (
	"equi_genea_herd_service/internal/db"
	herdpb "equi_genea_herd_service/internal/pb/api/herd"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type Herd struct {
	ID          string
	Name        string
	Description *string
	AccountID   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (h *Herd) LoadFromDB(dbHerd *db.Herd) {
	if dbHerd == nil {
		return
	}

	h.ID = dbHerd.ID.String()
	h.Name = dbHerd.Name

	if dbHerd.Description.Valid {
		h.Description = &dbHerd.Description.String
	} else {
		h.Description = nil
	}

	h.AccountID = dbHerd.AccountID.String()
	h.CreatedAt = dbHerd.CreatedAt.Time
	h.UpdatedAt = dbHerd.UpdatedAt.Time
}

func (h *Herd) ToHerdPB() *herdpb.Herd {
	return &herdpb.Herd{
		Id:          h.ID,
		Name:        h.Name,
		Description: h.Description,
		AccountId:   h.AccountID,
		CreatedAt:   timestamppb.New(h.CreatedAt),
		UpdatedAt:   timestamppb.New(h.UpdatedAt),
	}
}

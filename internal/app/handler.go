package app

import (
	"context"
	herdpb "equi_genea_herd_service/internal/pb/api/herd"
	"equi_genea_herd_service/internal/service"

	"github.com/google/uuid"
)

type HerdHandler struct {
	service *service.HerdService
	herdpb.UnimplementedHerdServiceServer
}

func (h *HerdHandler) GetHerdById(ctx context.Context, in *herdpb.GetHerdByIdRequest) (*herdpb.GetHerdByIdResponse, error) {
	parsedUUID, err := uuid.Parse(in.Id)
	if err != nil {
		return nil, err
	}

	herd, err := h.service.GetHerdByID(ctx, parsedUUID)
	if err != nil {
		return nil, err
	}

	return &herdpb.GetHerdByIdResponse{Herd: herd.ToHerdPB()}, nil
}

func (h *HerdHandler) GetHerdList(ctx context.Context, in *herdpb.GetHerdListRequest) (*herdpb.GetHerdListResponse, error) {
	herds, totalCount, err := h.service.GetHerdList(ctx, in.Limit, in.Page, in.Search, in.AccountId)
	if err != nil {
		return nil, err
	}

	pbHerds := make([]*herdpb.Herd, len(herds))
	for i, herd := range herds {
		pbHerds[i] = herd.ToHerdPB()
	}

	return &herdpb.GetHerdListResponse{
		Herds:      pbHerds,
		TotalCount: totalCount,
	}, nil
}

func (h *HerdHandler) CreateHerd(ctx context.Context, in *herdpb.CreateHerdRequest) (*herdpb.CreateHerdResponse, error) {
	herd, err := h.service.CreateHerd(ctx, in.Name, in.AccountId, in.Description)
	if err != nil {
		return nil, err
	}

	return &herdpb.CreateHerdResponse{
		Herd: herd.ToHerdPB(),
	}, nil
}

func NewAccountHandler(service *service.HerdService) *HerdHandler {
	return &HerdHandler{service: service}
}

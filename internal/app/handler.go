package app

import (
	"context"
	herdpb "equi_genea_herd_service/internal/pb/api/herd"
	"equi_genea_herd_service/internal/service"
)

type AccountHandler struct {
	service *service.HerdService
	herdpb.UnimplementedHerdServiceServer
}

func (h *AccountHandler) GetHerdList(ctx context.Context, in *herdpb.GetHerdListRequest) (*herdpb.GetHerdListResponse, error) {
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

func (h *AccountHandler) CreateHerd(ctx context.Context, in *herdpb.CreateHerdRequest) (*herdpb.CreateHerdResponse, error) {
	herd, err := h.service.CreateHerd(ctx, in.Name, in.AccountId, in.Description)
	if err != nil {
		return nil, err
	}

	return &herdpb.CreateHerdResponse{
		Herd: herd.ToHerdPB(),
	}, nil
}

func NewAccountHandler(service *service.HerdService) *AccountHandler {
	return &AccountHandler{service: service}
}

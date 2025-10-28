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

func (a *AccountHandler) CreateHerd(ctx context.Context, in *herdpb.CreateHerdRequest) (*herdpb.CreateHerdResponse, error) {
	herd, err := a.service.CreateHerd(ctx, in.Name, in.AccountId, in.Description)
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

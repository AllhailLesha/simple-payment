package wallets_transport_http

import (
	"context"
	"net/http"
	core_domain "simple-payment/internal/core/domain"
	core_http_server "simple-payment/internal/core/transport/http/server"
	"uuid"
)

type WalletsHTTPHandler struct {
	walletsService WalletsService
}

func NewWalletsHTTPHandler(ws WalletsService) *WalletsHTTPHandler {
	return &WalletsHTTPHandler{
		walletsService: ws,
	}
}

type WalletsService interface {
	CreateWallet(
		ctx context.Context,
		name *string,
		currency *string,
		userId uuid.UUID,
	) (core_domain.Wallet, error)

	GetWallets(
		ctx context.Context,
		userId *uuid.UUID,
		limit *int,
		offset *int,
	) ([]core_domain.Wallet, error)

	GetWallet(
		ctx context.Context,
		id uuid.UUID,
	) (core_domain.Wallet, error)

	DeleteWallet(
		ctx context.Context,
		id uuid.UUID,
	) error

	PatchWallet(
		ctx context.Context,
		walletPatch core_domain.WalletPatch,
		id uuid.UUID,
	) (core_domain.Wallet, error)
}

func (h *WalletsHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/wallets",
			Handler: h.CreateWallets,
		},
		{
			Method:  http.MethodGet,
			Path:    "/wallets",
			Handler: h.GetWallets,
		},
		{
			Method:  http.MethodGet,
			Path:    "/wallets/{id}",
			Handler: h.GetWallet,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/wallets/{id}",
			Handler: h.DeleteWallet,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/wallets/{id}",
			Handler: h.PatchWallet,
		},
	}
}

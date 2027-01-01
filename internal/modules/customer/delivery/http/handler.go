package http

import (
	nethttp "net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ORG/management-wifi-backend/internal/modules/customer/domain"
	"github.com/ORG/management-wifi-backend/internal/modules/customer/usecase"
	"github.com/ORG/management-wifi-backend/internal/platform/httpx"
)

type Handler struct{ svc *usecase.Service }

func NewHandler(svc *usecase.Service) *Handler { return &Handler{svc: svc} }

type customerResponse struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	PhoneWA   string `json:"phone_wa"`
	Address   string `json:"address"`
	PackageID string `json:"package_id"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

func toResponse(c domain.Customer) customerResponse {
	return customerResponse{ID: c.ID, Code: c.Code, Name: c.Name, PhoneWA: c.PhoneWA,
		Address: c.Address, PackageID: c.PackageID, Status: string(c.Status),
		CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339)}
}

type createCustomerRequest struct {
	Name      string `json:"name" binding:"required"`
	PhoneWA   string `json:"phone_wa" binding:"required"`
	Address   string `json:"address"`
	PackageID string `json:"package_id" binding:"required"`
}

// Create godoc
// @Summary  Tambah pelanggan
// @Tags     customers
// @Accept   json
// @Produce  json
// @Param    body body createCustomerRequest true "Data pelanggan"
// @Success  201 {object} customerResponse
// @Router   /customers [post]
func (h *Handler) Create(c *gin.Context) {
	var req createCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.ErrValidation)
		return
	}
	cst, err := h.svc.CreateCustomer(c.Request.Context(), usecase.CreateCustomerInput{
		Name: req.Name, PhoneWA: req.PhoneWA, Address: req.Address, PackageID: req.PackageID})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, nethttp.StatusCreated, toResponse(cst))
}

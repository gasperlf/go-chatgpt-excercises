package orders

import (
	"net/http"

	"github.com/gasperlf/ecom/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {

	var params createOrderParams
	if err := json.Read(r, &params); err != nil {
		json.Write(w, http.StatusBadRequest, err)
		return
	}

	orderID, err := h.service.PlaceOrder(r.Context(), params)
	if err != nil {
		json.Write(w, http.StatusInternalServerError, err)
		return
	}
	json.Write(w, http.StatusOK, struct {
		OrderID int64 `json:"order_id"`
	}{
		OrderID: orderID,
	})
}

package products

import (
	"log"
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

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {

	// 1. call the service to get the list of products
	err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Printf("Error listing products")
		json.Write(w, http.StatusInternalServerError, err)
		return
	}

	// 2. return the list of products as JSON
	products := struct {
		Products []string `json:"products"`
	}{}

	json.Write(w, http.StatusOK, products)
}

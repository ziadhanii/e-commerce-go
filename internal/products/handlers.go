package products

import "net/http"

type handler struct {
	service service
}

func NewHandler(service service) *handler {
	return &handler{service: service}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	// 1.Call the service to get the list of products
	// 2.Return the list of products as a response

}

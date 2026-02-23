package routes

import (
	"net/http"

	"github.com/gorilla/mux"

	"delivery/internal/handlers"
)

func SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("API OK 🚀"))
	}).Methods("GET")

	r.HandleFunc("/deliveries", handlers.CreateDelivery).Methods("POST")
	r.HandleFunc("/deliveries", handlers.ListDeliveries).Methods("GET")
	r.HandleFunc("/deliveries/update-status", handlers.UpdateDeliveryStatus).Methods("POST")
	r.HandleFunc("/companies", handlers.CreateCompany).Methods("POST")
	r.HandleFunc("/motoboys", handlers.CreateMotoboy).Methods("POST")

	return r
}

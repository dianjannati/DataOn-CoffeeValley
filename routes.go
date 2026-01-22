package routes

import (
	"coffee-valley-api-dian/controllers"
	"coffee-valley-api-dian/middleware"
	"net/http"
	"github.com/gorilla/mux"
)

func SetupRoutes() http.Handler {
	r := mux.NewRouter()

	api := r.PathPrefix("/api").Subrouter()

	api.HandleFunc("/login", controllers.Login).Methods("POST")
	api.HandleFunc("/logout", controllers.Logout).Methods("POST")

	api.HandleFunc("/home/beans", middleware.JWTAuth(controllers.GetHomeBeans)).Methods("GET")
	api.HandleFunc("/beans", middleware.JWTAuth(controllers.GetAllBeans)).Methods("GET")

	api.HandleFunc("/distributors", middleware.JWTAuth(controllers.GetDistributors)).Methods("GET")
	api.HandleFunc("/distributors/{id}", middleware.JWTAuth(controllers.GetDistributor)).Methods("GET")
	api.HandleFunc("/distributors", middleware.JWTAuth(controllers.CreateDistributor)).Methods("POST")
	api.HandleFunc("/distributors/{id}", middleware.JWTAuth(controllers.UpdateDistributor)).Methods("PUT")
	api.HandleFunc("/distributors/{id}", middleware.JWTAuth(controllers.DeleteDistributor)).Methods("DELETE")

	api.HandleFunc("/uploads", middleware.JWTAuth(controllers.GetUploads)).Methods("GET")
	api.HandleFunc("/upload", middleware.JWTAuth(controllers.UploadFile)).Methods("POST")

	r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))

	return middleware.CORS(r)
}

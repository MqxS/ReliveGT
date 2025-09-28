package main

import (
	"PhotoNotes/src/api"
	"PhotoNotes/src/datastore"
	"PhotoNotes/src/middleware"
	"PhotoNotes/src/render"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: "02 Jan 3:04:05 PM MST",
	})

	datastore.Connect(3 * time.Second)
	defer datastore.Disconnect()

	router := mux.NewRouter().StrictSlash(true)
	router.Use(middleware.Logger)
	router.HandleFunc("/login", render.Login)
	router.HandleFunc("/register", render.Register)
	router.NotFoundHandler = http.HandlerFunc(render.Error404)

	authenticatedRouter := router.NewRoute().Subrouter()
	authenticatedRouter.Use(middleware.Authenticated)
	authenticatedRouter.HandleFunc("/", render.Home)

	apiRoute := router.PathPrefix("/api").Subrouter()
	apiRoute.HandleFunc("/login", api.Login).Methods("POST")
	apiRoute.HandleFunc("/register", api.Register).Methods("POST")
	apiRoute.HandleFunc("/device-upload/{id}", api.DeviceUpload).Methods("POST")
	apiRoute.HandleFunc("/add-event/{id}", api.AddEvent)
	apiRoute.HandleFunc("/calender/{id}", api.GetCalender)

	authenticatedAPIRoute := apiRoute.NewRoute().Subrouter()
	authenticatedAPIRoute.Use(middleware.Authenticated)
	authenticatedAPIRoute.HandleFunc("/add-task", api.AddTask).Methods("POST")
	authenticatedAPIRoute.HandleFunc("/update-event/{id}", api.UpdateEvent).Methods("POST")
	authenticatedAPIRoute.HandleFunc("/remove-event/{id}", api.RemoveEvent).Methods("DELETE")
	authenticatedAPIRoute.HandleFunc("/logout", api.Logout)

	router.PathPrefix("/").Handler(http.FileServer(http.Dir("./dist/static/")))

	log.Info().Msg("Starting webserver on port 8080...")
	err := http.ListenAndServe(fmt.Sprintf(":%v", "8080"), router)
	if err != nil {
		log.Error().Err(err).Msg("Failed to start webserver.")
	}
}

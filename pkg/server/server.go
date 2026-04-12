package server

import (
	"TODO_list/pkg/api"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func StartServer(webDir string) {

	r := chi.NewRouter()

	api.InitApi(r)

	r.Handle("/*", http.StripPrefix("/", http.FileServer(http.Dir(webDir))))

	err := http.ListenAndServe(":7540", r)
	if err != nil {
		panic(err)
	}
}

package web

import "net/http"

func (handler *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handler.IndexHandler)
	mux.HandleFunc("/monuments/create", handler.CreateHandler)
	mux.HandleFunc("/monuments/edit", handler.EditHandler)
	mux.HandleFunc("/monuments/delete", handler.DeleteHandler)
	mux.HandleFunc("/districts", handler.DistrictListHandler)
	mux.HandleFunc("/districts/create", handler.DistrictCreateHandler)
	mux.HandleFunc("/districts/edit", handler.DistrictEditHandler)
	mux.HandleFunc("/districts/delete", handler.DistrictDeleteHandler)
	mux.HandleFunc("/styles", handler.StyleListHandler)
	mux.HandleFunc("/styles/create", handler.StyleCreateHandler)
	mux.HandleFunc("/styles/edit", handler.StyleEditHandler)
	mux.HandleFunc("/styles/delete", handler.StyleDeleteHandler)
	mux.HandleFunc("/architects", handler.ArchitectListHandler)
	mux.HandleFunc("/architects/create", handler.ArchitectCreateHandler)
	mux.HandleFunc("/architects/edit", handler.ArchitectEditHandler)
	mux.HandleFunc("/architects/delete", handler.ArchitectDeleteHandler)
	mux.HandleFunc("/visits", handler.VisitListHandler)
	mux.HandleFunc("/visits/create", handler.VisitCreateHandler)
	mux.HandleFunc("/visits/edit", handler.VisitEditHandler)
	mux.HandleFunc("/visits/delete", handler.VisitDeleteHandler)
	mux.HandleFunc("/analytics", handler.AnalyticsHandler)
	return mux
}

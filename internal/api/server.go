package api

import (
	"net/http"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"icearena/internal/service"
)

type Server struct {
	runtime *service.Runtime
	webRoot string
	router  chi.Router
}

func NewServer(runtime *service.Runtime, webRoot string) *Server {
	value := &Server{runtime: runtime, webRoot: filepath.Clean(webRoot), router: chi.NewRouter()}
	value.routes()
	return value
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) routes() {
	s.router.Use(middleware.RequestID)
	s.router.Use(middleware.RealIP)
	s.router.Use(middleware.Recoverer)
	s.router.Get("/healthz", s.health)
	s.router.Get("/", s.page("operations.html"))
	s.router.Get("/operations", s.page("operations.html"))
	s.router.Get("/equipment", s.page("equipment.html"))
	s.router.Get("/interlocks", s.page("interlocks.html"))
	s.router.Get("/incidents", s.page("incidents.html"))
	s.router.Handle("/assets/*", http.StripPrefix("/assets/", http.FileServer(http.Dir(s.webRoot))))
	s.router.Route("/api", func(router chi.Router) {
		router.Get("/runtime", s.diagnostics)
		router.Get("/events", s.events)
		router.Get("/operations", s.operations)
		router.Post("/operations/sessions", s.startSession)
		router.Post("/operations/sessions/{rinkID}/transition", s.transitionSession)
		router.Post("/operations/cooling", s.startCooling)
		router.Post("/operations/resurface", s.startResurface)
		router.Post("/operations/resurface/{runID}/progress", s.updateResurface)
		router.Post("/operations/resurface/{runID}/cancel", s.cancelResurface)
		router.Post("/operations/resurface/{runID}/complete", s.completeResurface)
		router.Post("/operations/defrost", s.startDefrost)
		router.Post("/operations/defrost/{taskID}/complete", s.completeDefrost)
		router.Post("/operations/defrost/{taskID}/cancel", s.cancelDefrost)
		router.Get("/equipment", s.equipment)
		router.Post("/equipment/environment", s.environment)
		router.Post("/equipment/brine/{rinkID}/reverse", s.beginBrineReverse)
		router.Post("/equipment/brine/{circuitID}/confirm", s.confirmBrineReverse)
		router.Post("/equipment/chillers/{unitID}/switch", s.switchChillerLoop)
		router.Put("/equipment/humidity-policy", s.updateHumidityPolicy)
		router.Get("/interlocks", s.interlocks)
		router.Post("/interlocks/evaluate", s.evaluatePermit)
		router.Post("/interlocks/{rinkID}/close", s.closeRink)
		router.Get("/incidents", s.incidents)
		router.Post("/incidents/{incidentID}/clear", s.clearIncident)
	})
}

func (s *Server) page(name string) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		http.ServeFile(writer, request, filepath.Join(s.webRoot, name))
	}
}

package http

import (
	"encoding/json"
	"fmt"
	"github.com/BohdanBoriak/boilerplate-go-back/config"
	"github.com/BohdanBoriak/boilerplate-go-back/config/container"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/app"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/controllers"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/middlewares"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5/middleware"
)

func Router(cont container.Container) http.Handler {

	router := chi.NewRouter()

	router.Use(middleware.RedirectSlashes, middleware.Logger, cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*", "capacitor://localhost"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	router.Route("/api", func(apiRouter chi.Router) {
		// Health
		apiRouter.Route("/ping", func(healthRouter chi.Router) {
			healthRouter.Get("/", PingHandler())
			healthRouter.Handle("/*", NotFoundJSON())
		})

		apiRouter.Route("/v1", func(apiRouter chi.Router) {
			// Public routes
			apiRouter.Group(func(apiRouter chi.Router) {
				apiRouter.Route("/auth", func(apiRouter chi.Router) {
					AuthRouter(apiRouter, cont.AuthController, cont.AuthMw)
				})
			})

			// Protected routes
			apiRouter.Group(func(apiRouter chi.Router) {
				apiRouter.Use(cont.AuthMw)

				UserRouter(apiRouter, cont.UserController)
				OrganizationRouter(apiRouter, cont.OrganizationController, cont.OrganizationService)
				RoomRouter(apiRouter, cont.RoomController, cont.OrganizationService, cont.RoomService)
				DeviceRouter(apiRouter, cont.DeviceController, cont.OrganizationService, cont.DeviceService)
				MeasurementRouter(apiRouter, cont.MeasurementController, cont.DeviceService)
				EventRouter(apiRouter, cont.EventController, cont.DeviceService, cont.RoomService, cont.OrganizationService)
				apiRouter.Handle("/*", NotFoundJSON())
			})
		})
	})

	router.Get("/static/*", func(w http.ResponseWriter, r *http.Request) {
		workDir, _ := os.Getwd()
		filesDir := http.Dir(filepath.Join(workDir, config.GetConfiguration().FileStorageLocation))
		rctx := chi.RouteContext(r.Context())
		pathPrefix := strings.TrimSuffix(rctx.RoutePattern(), "/*")
		fs := http.StripPrefix(pathPrefix, http.FileServer(filesDir))
		fs.ServeHTTP(w, r)
	})

	return router
}

func AuthRouter(r chi.Router, ac controllers.AuthController, amw func(http.Handler) http.Handler) {
	r.Route("/", func(apiRouter chi.Router) {
		apiRouter.Post(
			"/register",
			ac.Register(),
		)
		apiRouter.Post(
			"/login",
			ac.Login(),
		)
		apiRouter.With(amw).Post(
			"/logout",
			ac.Logout(),
		)
	})
}

func UserRouter(r chi.Router, uc controllers.UserController) {
	r.Route("/users", func(apiRouter chi.Router) {
		apiRouter.Get(
			"/",
			uc.FindMe(),
		)
		apiRouter.Put(
			"/",
			uc.Update(),
		)
		apiRouter.Delete(
			"/",
			uc.Delete(),
		)
	})
}

func OrganizationRouter(r chi.Router, oc controllers.OrganizationController, os app.OrganizationService) {
	r.Route("/organizations", func(apiRouter chi.Router) {
		apiRouter.Get("/", oc.FindByUser())
		apiRouter.Post("/", oc.Save())

		apiRouter.Route("/{orgId}", func(orgRouter chi.Router) {
			orgRouter.Use(middlewares.PathObject("orgId", controllers.OrgKey, os))
			orgRouter.Get("/", oc.Find())
			orgRouter.Put("/", oc.Update())
			orgRouter.Delete("/", oc.Delete())
		})
	})
}

func RoomRouter(r chi.Router, rc controllers.RoomController, os app.OrganizationService, rs app.RoomService) {
	r.Route("/organizations/{orgId}/rooms", func(apiRouter chi.Router) {
		apiRouter.Use(middlewares.PathObject("orgId", controllers.OrgKey, os))
		apiRouter.Get("/", rc.FindByOrganization())
		apiRouter.Post("/", rc.Save())

		apiRouter.Route("/{roomId}", func(roomRouter chi.Router) {
			roomRouter.Use(middlewares.PathObject("roomId", controllers.RoomKey, rs))
			roomRouter.Get("/", rc.Find())
			roomRouter.Put("/", rc.Update())
			roomRouter.Delete("/", rc.Delete())
		})
	})
}

func DeviceRouter(r chi.Router, dc controllers.DeviceController, os app.OrganizationService, ds app.DeviceService) {
	r.Route("/organizations/{orgId}/devices", func(apiRouter chi.Router) {
		apiRouter.Use(middlewares.PathObject("orgId", controllers.OrgKey, os))
		apiRouter.Get("/", dc.FindByOrganization())
		apiRouter.Post("/", dc.Save())

		apiRouter.Route("/{deviceId}", func(devRouter chi.Router) {
			devRouter.Use(middlewares.PathObject("deviceId", controllers.DeviceKey, ds))
			devRouter.Get("/", dc.Find())
			devRouter.Put("/", dc.Update())
			devRouter.Delete("/", dc.Delete())
			devRouter.Post("/install/{roomId}", dc.Install())
			devRouter.Post("/uninstall", dc.Uninstall())
		})
	})
}

func MeasurementRouter(r chi.Router, mc controllers.MeasurementController, ds app.DeviceService) {
	r.Route("/devices/{deviceId}/measurements", func(apiRouter chi.Router) {
		apiRouter.Use(middlewares.PathObject("deviceId", controllers.DeviceKey, ds))
		apiRouter.Get("/", mc.FindByDevice())
		apiRouter.Post("/", mc.Save())
	})
}

func EventRouter(r chi.Router, ec controllers.EventController, ds app.DeviceService, rs app.RoomService, os app.OrganizationService) {
	r.Route("/devices/{deviceId}/events", func(apiRouter chi.Router) {
		apiRouter.Use(middlewares.PathObject("deviceId", controllers.DeviceKey, ds))
		apiRouter.Get("/", ec.FindByDevice())
		apiRouter.Post("/", ec.Save())
	})

	r.Route("/organizations/{orgId}/rooms/{roomId}/energy", func(apiRouter chi.Router) {
		apiRouter.Use(middlewares.PathObject("orgId", controllers.OrgKey, os))
		apiRouter.Use(middlewares.PathObject("roomId", controllers.RoomKey, rs))
		apiRouter.Get("/", ec.FindByRoomWithEnergy())
	})

	r.Route("/organizations/{orgId}/energy", func(apiRouter chi.Router) {
		apiRouter.Use(middlewares.PathObject("orgId", controllers.OrgKey, os))
		apiRouter.Get("/", ec.FindByOrganizationWithEnergy())
	})
}

func NotFoundJSON() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		err := json.NewEncoder(w).Encode("Resource Not Found")
		if err != nil {
			fmt.Printf("writing response: %s", err)
		}
	}
}

func PingHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		err := json.NewEncoder(w).Encode("Ok")
		if err != nil {
			fmt.Printf("writing response: %s", err)
		}
	}
}

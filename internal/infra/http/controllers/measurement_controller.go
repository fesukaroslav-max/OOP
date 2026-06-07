package controllers

import (
	"log"
	"net/http"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/app"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/requests"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/resources"
)

type MeasurementController struct {
	measurementService app.MeasurementService
}

func NewMeasurementController(ms app.MeasurementService) MeasurementController {
	return MeasurementController{
		measurementService: ms,
	}
}

func (c MeasurementController) Save() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m, err := requests.Bind(r, requests.MeasurementRequest{}, domain.Measurement{})
		if err != nil {
			log.Printf("MeasurementController: %s", err)
			BadRequest(w, err)
			return
		}

		m, err = c.measurementService.Save(m)
		if err != nil {
			log.Printf("MeasurementController: %s", err)
			InternalServerError(w, err)
			return
		}

		var mDto resources.MeasurementDto
		Created(w, mDto.DomainToDto(m))
	}
}

func (c MeasurementController) FindByDevice() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dev := r.Context().Value(DeviceKey).(domain.Device)
		period := r.URL.Query().Get("period")

		var measurements []domain.Measurement
		var err error
		if period != "" {
			measurements, err = c.measurementService.FindByDeviceIdAndPeriod(dev.Id, period)
		} else {
			measurements, err = c.measurementService.FindByDeviceId(dev.Id)
		}
		if err != nil {
			log.Printf("MeasurementController: %s", err)
			InternalServerError(w, err)
			return
		}

		var mDto resources.MeasurementDto
		Success(w, mDto.DomainToDtoCollection(measurements))
	}
}

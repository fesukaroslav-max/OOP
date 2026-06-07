package controllers

import (
	"log"
	"net/http"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/app"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/requests"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/resources"
)

type EventController struct {
	eventService app.EventService
}

func NewEventController(es app.EventService) EventController {
	return EventController{
		eventService: es,
	}
}

func (c EventController) Save() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		e, err := requests.Bind(r, requests.EventRequest{}, domain.Event{})
		if err != nil {
			log.Printf("EventController: %s", err)
			BadRequest(w, err)
			return
		}

		e, err = c.eventService.Save(e)
		if err != nil {
			log.Printf("EventController: %s", err)
			InternalServerError(w, err)
			return
		}

		var eDto resources.EventDto
		Created(w, eDto.DomainToDto(e))
	}
}

func (c EventController) FindByDevice() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dev := r.Context().Value(DeviceKey).(domain.Device)
		events, err := c.eventService.FindByDeviceId(dev.Id)
		if err != nil {
			log.Printf("EventController: %s", err)
			InternalServerError(w, err)
			return
		}

		var eDto resources.EventDto
		Success(w, eDto.DomainToDtoCollection(events))
	}
}

func (c EventController) FindByRoomWithEnergy() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		room := r.Context().Value(RoomKey).(domain.Room)
		period := r.URL.Query().Get("period")

		events, err := c.eventService.FindByRoomIdAndPeriod(room.Id, period)
		if err != nil {
			log.Printf("EventController: %s", err)
			InternalServerError(w, err)
			return
		}

		var totalPower float64
		for _, e := range events {
			if e.Action == "ON" {
				totalPower += 1
			}
		}

		var eDto resources.EventDto
		Success(w, resources.EnergyConsumptionDto{
			TotalPower: totalPower,
			Events:     eDto.DomainToDtoCollection(events),
		})
	}
}

func (c EventController) FindByOrganizationWithEnergy() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		org := r.Context().Value(OrgKey).(domain.Organization)
		period := r.URL.Query().Get("period")

		events, err := c.eventService.FindByOrganizationIdAndPeriod(org.Id, period)
		if err != nil {
			log.Printf("EventController: %s", err)
			InternalServerError(w, err)
			return
		}

		var totalPower float64
		for _, e := range events {
			if e.Action == "ON" {
				totalPower += 1
			}
		}

		var eDto resources.EventDto
		Success(w, resources.EnergyConsumptionDto{
			TotalPower: totalPower,
			Events:     eDto.DomainToDtoCollection(events),
		})
	}
}

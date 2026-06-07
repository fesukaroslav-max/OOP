package controllers

import (
	"log"
	"net/http"
	"strconv"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/app"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/requests"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/resources"
	"github.com/go-chi/chi/v5"
)

type DeviceController struct {
	deviceService app.DeviceService
}

func NewDeviceController(ds app.DeviceService) DeviceController {
	return DeviceController{
		deviceService: ds,
	}
}

func (c DeviceController) Save() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		org := r.Context().Value(OrgKey).(domain.Organization)
		dev, err := requests.Bind(r, requests.DeviceRequest{}, domain.Device{})
		if err != nil {
			log.Printf("DeviceController: %s", err)
			BadRequest(w, err)
			return
		}

		dev.OrganizationId = org.Id
		if dev.Category == domain.DeviceCategoryActuator && dev.PowerConsumption == nil {
			BadRequest(w, err)
			return
		}
		if dev.Category == domain.DeviceCategorySensor && dev.Units == nil {
			BadRequest(w, err)
			return
		}

		dev, err = c.deviceService.Save(dev)
		if err != nil {
			log.Printf("DeviceController: %s", err)
			InternalServerError(w, err)
			return
		}

		var devDto resources.DeviceDto
		Created(w, devDto.DomainToDto(dev))
	}
}

func (c DeviceController) FindByOrganization() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		org := r.Context().Value(OrgKey).(domain.Organization)
		devices, err := c.deviceService.FindByOrganizationId(org.Id)
		if err != nil {
			log.Printf("DeviceController: %s", err)
			InternalServerError(w, err)
			return
		}

		var devDto resources.DeviceDto
		Success(w, devDto.DomainToDtoCollection(devices))
	}
}

func (c DeviceController) Find() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dev := r.Context().Value(DeviceKey).(domain.Device)
		var devDto resources.DeviceDto
		Success(w, devDto.DomainToDto(dev))
	}
}

func (c DeviceController) Install() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dev := r.Context().Value(DeviceKey).(domain.Device)
		roomIdStr := chi.URLParam(r, "roomId")
		roomId, err := strconv.ParseUint(roomIdStr, 10, 64)
		if err != nil {
			BadRequest(w, err)
			return
		}

		dev, err = c.deviceService.Install(dev.Id, roomId)
		if err != nil {
			log.Printf("DeviceController: %s", err)
			InternalServerError(w, err)
			return
		}

		var devDto resources.DeviceDto
		Success(w, devDto.DomainToDto(dev))
	}
}

func (c DeviceController) Uninstall() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dev := r.Context().Value(DeviceKey).(domain.Device)
		dev, err := c.deviceService.Uninstall(dev.Id)
		if err != nil {
			log.Printf("DeviceController: %s", err)
			InternalServerError(w, err)
			return
		}

		var devDto resources.DeviceDto
		Success(w, devDto.DomainToDto(dev))
	}
}

func (c DeviceController) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dev := r.Context().Value(DeviceKey).(domain.Device)
		devReq, err := requests.Bind(r, requests.DeviceRequest{}, domain.Device{})
		if err != nil {
			log.Printf("DeviceController: %s", err)
			BadRequest(w, err)
			return
		}

		dev.GUID = devReq.GUID
		dev.InventoryNumber = devReq.InventoryNumber
		dev.SerialNumber = devReq.SerialNumber
		dev.Characteristics = devReq.Characteristics
		dev.Category = devReq.Category
		dev.Units = devReq.Units
		dev.PowerConsumption = devReq.PowerConsumption

		dev, err = c.deviceService.Update(dev)
		if err != nil {
			log.Printf("DeviceController: %s", err)
			InternalServerError(w, err)
			return
		}

		var devDto resources.DeviceDto
		Success(w, devDto.DomainToDto(dev))
	}
}

func (c DeviceController) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dev := r.Context().Value(DeviceKey).(domain.Device)
		err := c.deviceService.Delete(dev.Id)
		if err != nil {
			log.Printf("DeviceController: %s", err)
			InternalServerError(w, err)
			return
		}
		Ok(w)
	}
}

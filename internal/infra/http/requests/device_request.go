package requests

import "github.com/BohdanBoriak/boilerplate-go-back/internal/domain"

type DeviceRequest struct {
	GUID             string               `json:"guid" validate:"required"`
	InventoryNumber  string               `json:"inventoryNumber"`
	SerialNumber     string               `json:"serialNumber"`
	Characteristics  string               `json:"characteristics"`
	Category         domain.DeviceCategory `json:"category" validate:"required,oneof=SENSOR ACTUATOR"`
	Units            *string              `json:"units"`
	PowerConsumption *float64             `json:"powerConsumption"`
}

func (r DeviceRequest) ToDomainModel() (interface{}, error) {
	return domain.Device{
		GUID:             r.GUID,
		InventoryNumber:  r.InventoryNumber,
		SerialNumber:     r.SerialNumber,
		Characteristics:  r.Characteristics,
		Category:         r.Category,
		Units:            r.Units,
		PowerConsumption: r.PowerConsumption,
	}, nil
}

type DeviceInstallRequest struct {
	RoomId uint64 `json:"roomId" validate:"required"`
}

func (r DeviceInstallRequest) ToDomainModel() (interface{}, error) {
	return r.RoomId, nil
}

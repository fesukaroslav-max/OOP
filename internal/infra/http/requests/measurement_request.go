package requests

import "github.com/BohdanBoriak/boilerplate-go-back/internal/domain"

type MeasurementRequest struct {
	DeviceId uint64  `json:"deviceId" validate:"required"`
	RoomId   uint64  `json:"roomId" validate:"required"`
	Value    float64 `json:"value" validate:"required"`
}

func (r MeasurementRequest) ToDomainModel() (interface{}, error) {
	return domain.Measurement{
		DeviceId: r.DeviceId,
		RoomId:   r.RoomId,
		Value:    r.Value,
	}, nil
}

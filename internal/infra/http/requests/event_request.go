package requests

import "github.com/BohdanBoriak/boilerplate-go-back/internal/domain"

type EventRequest struct {
	DeviceId uint64 `json:"deviceId" validate:"required"`
	RoomId   uint64 `json:"roomId" validate:"required"`
	Action   string `json:"action" validate:"required,oneof=ON OFF"`
}

func (r EventRequest) ToDomainModel() (interface{}, error) {
	return domain.Event{
		DeviceId: r.DeviceId,
		RoomId:   r.RoomId,
		Action:   r.Action,
	}, nil
}

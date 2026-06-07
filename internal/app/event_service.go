package app

import (
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
	"log"
)

type EventService interface {
	Save(e domain.Event) (domain.Event, error)
	FindByDeviceId(deviceId uint64) ([]domain.Event, error)
	FindByRoomIdAndPeriod(roomId uint64, period string) ([]domain.Event, error)
	FindByOrganizationIdAndPeriod(orgId uint64, period string) ([]domain.Event, error)
}

type eventService struct {
	eventRepo database.EventRepository
}

func NewEventService(eventRepo database.EventRepository) EventService {
	return eventService{
		eventRepo: eventRepo,
	}
}

func (s eventService) Save(e domain.Event) (domain.Event, error) {
	e, err := s.eventRepo.Save(e)
	if err != nil {
		log.Printf("EventService: %s", err)
		return domain.Event{}, err
	}
	return e, nil
}

func (s eventService) FindByDeviceId(deviceId uint64) ([]domain.Event, error) {
	events, err := s.eventRepo.FindByDeviceId(deviceId)
	if err != nil {
		log.Printf("EventService: %s", err)
		return nil, err
	}
	return events, nil
}

func (s eventService) FindByRoomIdAndPeriod(roomId uint64, period string) ([]domain.Event, error) {
	now := time.Now()
	var from time.Time
	switch period {
	case "day":
		from = now.AddDate(0, 0, -1)
	case "week":
		from = now.AddDate(0, 0, -7)
	case "month":
		from = now.AddDate(0, -1, 0)
	default:
		from = now.AddDate(0, 0, -1)
	}

	events, err := s.eventRepo.FindByRoomIdAndPeriod(roomId, from, now)
	if err != nil {
		log.Printf("EventService: %s", err)
		return nil, err
	}
	return events, nil
}

func (s eventService) FindByOrganizationIdAndPeriod(orgId uint64, period string) ([]domain.Event, error) {
	now := time.Now()
	var from time.Time
	switch period {
	case "day":
		from = now.AddDate(0, 0, -1)
	case "week":
		from = now.AddDate(0, 0, -7)
	case "month":
		from = now.AddDate(0, -1, 0)
	default:
		from = now.AddDate(0, 0, -1)
	}

	events, err := s.eventRepo.FindByOrganizationIdAndPeriod(orgId, from, now)
	if err != nil {
		log.Printf("EventService: %s", err)
		return nil, err
	}
	return events, nil
}

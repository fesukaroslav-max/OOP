package app

import (
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
	"log"
)

type MeasurementService interface {
	Save(m domain.Measurement) (domain.Measurement, error)
	FindByDeviceId(deviceId uint64) ([]domain.Measurement, error)
	FindByDeviceIdAndPeriod(deviceId uint64, period string) ([]domain.Measurement, error)
}

type measurementService struct {
	measurementRepo database.MeasurementRepository
}

func NewMeasurementService(measurementRepo database.MeasurementRepository) MeasurementService {
	return measurementService{
		measurementRepo: measurementRepo,
	}
}

func (s measurementService) Save(m domain.Measurement) (domain.Measurement, error) {
	m, err := s.measurementRepo.Save(m)
	if err != nil {
		log.Printf("MeasurementService: %s", err)
		return domain.Measurement{}, err
	}
	return m, nil
}

func (s measurementService) FindByDeviceId(deviceId uint64) ([]domain.Measurement, error) {
	measurements, err := s.measurementRepo.FindByDeviceId(deviceId)
	if err != nil {
		log.Printf("MeasurementService: %s", err)
		return nil, err
	}
	return measurements, nil
}

func (s measurementService) FindByDeviceIdAndPeriod(deviceId uint64, period string) ([]domain.Measurement, error) {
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

	measurements, err := s.measurementRepo.FindByDeviceIdAndPeriod(deviceId, from, now)
	if err != nil {
		log.Printf("MeasurementService: %s", err)
		return nil, err
	}
	return measurements, nil
}

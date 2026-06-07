package app

import (
	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
	"log"
)

type DeviceService interface {
	Save(dev domain.Device) (domain.Device, error)
	FindById(id uint64) (domain.Device, error)
	Find(id uint64) (interface{}, error)
	FindByOrganizationId(orgId uint64) ([]domain.Device, error)
	Install(deviceId uint64, roomId uint64) (domain.Device, error)
	Uninstall(deviceId uint64) (domain.Device, error)
	Update(dev domain.Device) (domain.Device, error)
	Delete(id uint64) error
}

type deviceService struct {
	deviceRepo database.DeviceRepository
}

func NewDeviceService(deviceRepo database.DeviceRepository) DeviceService {
	return deviceService{
		deviceRepo: deviceRepo,
	}
}

func (s deviceService) Save(dev domain.Device) (domain.Device, error) {
	dev, err := s.deviceRepo.Save(dev)
	if err != nil {
		log.Printf("DeviceService: %s", err)
		return domain.Device{}, err
	}
	return dev, nil
}

func (s deviceService) FindById(id uint64) (domain.Device, error) {
	dev, err := s.deviceRepo.FindById(id)
	if err != nil {
		log.Printf("DeviceService: %s", err)
		return domain.Device{}, err
	}
	return dev, nil
}

func (s deviceService) Find(id uint64) (interface{}, error) {
	dev, err := s.deviceRepo.FindById(id)
	if err != nil {
		log.Printf("DeviceService: %s", err)
		return nil, err
	}
	return dev, nil
}

func (s deviceService) FindByOrganizationId(orgId uint64) ([]domain.Device, error) {
	devices, err := s.deviceRepo.FindByOrganizationId(orgId)
	if err != nil {
		log.Printf("DeviceService: %s", err)
		return nil, err
	}
	return devices, nil
}

func (s deviceService) Install(deviceId uint64, roomId uint64) (domain.Device, error) {
	dev, err := s.deviceRepo.FindById(deviceId)
	if err != nil {
		log.Printf("DeviceService: %s", err)
		return domain.Device{}, err
	}
	dev.RoomId = &roomId
	dev, err = s.deviceRepo.Update(dev)
	if err != nil {
		log.Printf("DeviceService: %s", err)
		return domain.Device{}, err
	}
	return dev, nil
}

func (s deviceService) Uninstall(deviceId uint64) (domain.Device, error) {
	dev, err := s.deviceRepo.FindById(deviceId)
	if err != nil {
		log.Printf("DeviceService: %s", err)
		return domain.Device{}, err
	}
	dev.RoomId = nil
	dev, err = s.deviceRepo.Update(dev)
	if err != nil {
		log.Printf("DeviceService: %s", err)
		return domain.Device{}, err
	}
	return dev, nil
}

func (s deviceService) Update(dev domain.Device) (domain.Device, error) {
	dev, err := s.deviceRepo.Update(dev)
	if err != nil {
		log.Printf("DeviceService: %s", err)
		return domain.Device{}, err
	}
	return dev, nil
}

func (s deviceService) Delete(id uint64) error {
	err := s.deviceRepo.Delete(id)
	if err != nil {
		log.Printf("DeviceService: %s", err)
		return err
	}
	return nil
}

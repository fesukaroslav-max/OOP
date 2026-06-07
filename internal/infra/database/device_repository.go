package database

import (
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/upper/db/v4"
)

const DevicesTableName = "devices"

type device struct {
	Id               uint64              `db:"id,omitempty"`
	OrganizationId   uint64              `db:"organization_id"`
	RoomId           *uint64             `db:"room_id,omitempty"`
	GUID             string              `db:"guid"`
	InventoryNumber  string              `db:"inventory_number"`
	SerialNumber     string              `db:"serial_number"`
	Characteristics  string              `db:"characteristics"`
	Category         domain.DeviceCategory `db:"category"`
	Units            *string             `db:"units,omitempty"`
	PowerConsumption *float64            `db:"power_consumption,omitempty"`
	CreatedDate      time.Time           `db:"created_date,omitempty"`
	UpdatedDate      time.Time           `db:"updated_date,omitempty"`
	DeletedDate      *time.Time          `db:"deleted_date,omitempty"`
}

type DeviceRepository interface {
	Save(dev domain.Device) (domain.Device, error)
	FindById(id uint64) (domain.Device, error)
	FindByOrganizationId(orgId uint64) ([]domain.Device, error)
	FindByRoomId(roomId uint64) ([]domain.Device, error)
	Update(dev domain.Device) (domain.Device, error)
	Delete(id uint64) error
}

type deviceRepository struct {
	coll db.Collection
	sess db.Session
}

func NewDeviceRepository(dbSession db.Session) DeviceRepository {
	return deviceRepository{
		coll: dbSession.Collection(DevicesTableName),
		sess: dbSession,
	}
}

func (r deviceRepository) Save(d domain.Device) (domain.Device, error) {
	m := r.mapDomainToModel(d)
	m.CreatedDate, m.UpdatedDate = time.Now(), time.Now()
	err := r.coll.InsertReturning(&m)
	if err != nil {
		return domain.Device{}, err
	}
	return r.mapModelToDomain(m), nil
}

func (r deviceRepository) FindById(id uint64) (domain.Device, error) {
	var m device
	err := r.coll.Find(db.Cond{"id": id, "deleted_date": nil}).One(&m)
	if err != nil {
		return domain.Device{}, err
	}
	return r.mapModelToDomain(m), nil
}

func (r deviceRepository) FindByOrganizationId(orgId uint64) ([]domain.Device, error) {
	var devices []device
	err := r.coll.Find(db.Cond{"organization_id": orgId, "deleted_date": nil}).All(&devices)
	if err != nil {
		return nil, err
	}
	result := make([]domain.Device, len(devices))
	for i, d := range devices {
		result[i] = r.mapModelToDomain(d)
	}
	return result, nil
}

func (r deviceRepository) FindByRoomId(roomId uint64) ([]domain.Device, error) {
	var devices []device
	err := r.coll.Find(db.Cond{"room_id": roomId, "deleted_date": nil}).All(&devices)
	if err != nil {
		return nil, err
	}
	result := make([]domain.Device, len(devices))
	for i, d := range devices {
		result[i] = r.mapModelToDomain(d)
	}
	return result, nil
}

func (r deviceRepository) Update(d domain.Device) (domain.Device, error) {
	m := r.mapDomainToModel(d)
	m.UpdatedDate = time.Now()
	err := r.coll.Find(db.Cond{"id": m.Id, "deleted_date": nil}).Update(&m)
	if err != nil {
		return domain.Device{}, err
	}
	return r.mapModelToDomain(m), nil
}

func (r deviceRepository) Delete(id uint64) error {
	return r.coll.Find(db.Cond{"id": id, "deleted_date": nil}).Update(map[string]interface{}{"deleted_date": time.Now()})
}

func (r deviceRepository) mapDomainToModel(d domain.Device) device {
	return device{
		Id:               d.Id,
		OrganizationId:   d.OrganizationId,
		RoomId:           d.RoomId,
		GUID:             d.GUID,
		InventoryNumber:  d.InventoryNumber,
		SerialNumber:     d.SerialNumber,
		Characteristics:  d.Characteristics,
		Category:         d.Category,
		Units:            d.Units,
		PowerConsumption: d.PowerConsumption,
		CreatedDate:      d.CreatedDate,
		UpdatedDate:      d.UpdatedDate,
		DeletedDate:      d.DeletedDate,
	}
}

func (r deviceRepository) mapModelToDomain(m device) domain.Device {
	return domain.Device{
		Id:               m.Id,
		OrganizationId:   m.OrganizationId,
		RoomId:           m.RoomId,
		GUID:             m.GUID,
		InventoryNumber:  m.InventoryNumber,
		SerialNumber:     m.SerialNumber,
		Characteristics:  m.Characteristics,
		Category:         m.Category,
		Units:            m.Units,
		PowerConsumption: m.PowerConsumption,
		CreatedDate:      m.CreatedDate,
		UpdatedDate:      m.UpdatedDate,
		DeletedDate:      m.DeletedDate,
	}
}

package resources

import "github.com/BohdanBoriak/boilerplate-go-back/internal/domain"

type OrgDto struct {
	Id          uint64  `json:"id"`
	UserId      uint64  `json:"userId"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	City        string  `json:"city"`
	Address     string  `json:"address"`
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
}

type OrgsDto struct {
	Items []OrgDto `json:"items"`
	Total uint64   `json:"total"`
}

func (d OrgDto) DomainToDto(org domain.Organization) OrgDto {
	return OrgDto{
		Id:          org.Id,
		UserId:      org.UserId,
		Name:        org.Name,
		Description: org.Description,
		City:        org.City,
		Address:     org.Address,
		Lat:         org.Lat,
		Lon:         org.Lon,
	}
}

func (d OrgDto) DomainToDtoCollection(orgs []domain.Organization) []OrgDto {
	result := make([]OrgDto, len(orgs))
	for i, o := range orgs {
		result[i] = d.DomainToDto(o)
	}
	return result
}

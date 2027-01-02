package service

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
	"github.com/rizqyazhar/wargareport-backend/internal/dto"
	"github.com/rizqyazhar/wargareport-backend/internal/repository"
)

type AdminService struct {
	adr *repository.AdminRepository
	pool *pgxpool.Pool
}

func NewAdminService(adr *repository.AdminRepository, pool *pgxpool.Pool) *AdminService {
	return &AdminService{
		adr: adr,
		pool: pool,
	}
}

func (ads *AdminService) GetSla(ctx context.Context) ([]dto.Slas, error) {
	s, err := ads.adr.GetSla(ctx, ads.pool)

	if err != nil {
		return []dto.Slas{}, err
	} 

	slas := make([]dto.Slas, 0, len(s))

	for _, sla := range s {
		slas = append(slas, dto.Slas{
			Category: sla.Category,
			Agency: sla.Agency,
			Sla: sla.Sla,
			Status: sla.Status,
		})
	}

	return slas, nil
}

func (ads *AdminService) CreateAgency(
    ctx context.Context,
    agencyReq dto.CreateAgencyReq,
) error {
    if err := ads.adr.CreateAgency(ctx, ads.pool, agencyReq); err != nil {
        var pgErr *pgconn.PgError

        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return apierror.ErrDuplicate
        }

        return err
    }

    return nil
}

func (ads *AdminService) UpdateAgency(
    ctx context.Context,
    id string,
    reqUpd dto.UpdateAgencyReq,
) error {
    err := ads.adr.UpdateAgency(ctx, ads.pool, id, reqUpd)
    if err != nil {
        var pgErr *pgconn.PgError

        if errors.As(err, &pgErr) &&
            pgErr.Code == "23505" &&
            pgErr.ConstraintName == "agencies_email_key" {
            return apierror.ErrDuplicate
        }

        return err
    }

    return nil
}

func (ads *AdminService) GetAgencies(
    ctx context.Context,
) ([]dto.AgencyResponse, error) {
    agencies, err := ads.adr.GetAgencies(ctx, ads.pool)
    if err != nil {
        return nil, err
    }

    result := make([]dto.AgencyResponse, 0, len(agencies))

    for _, agency := range agencies {
        result = append(result, dto.AgencyResponse{
            ID:           agency.ID,
            Email:        agency.Email,
            Name:         agency.Name,
            Hotline:      agency.Hotline,
            Jurisdiction: agency.Jurisdiction,
            Address:      agency.Address,
            AvgResponse:  agency.AvgResponse,
            OpenCases:    agency.OpenCases,
        })
    }

    return result, nil
}
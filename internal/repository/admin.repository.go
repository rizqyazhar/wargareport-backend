package repository

import (
	"context"
	"log"

	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
	"github.com/rizqyazhar/wargareport-backend/internal/dto"
	"github.com/rizqyazhar/wargareport-backend/internal/model"
)

type AdminRepository struct{}

func NewAdminRepository() *AdminRepository {
	return &AdminRepository{}
}

func (adr *AdminRepository) GetSla(ctx context.Context, pool DBTX) ([]model.Slas, error) {
	sql := `
		SELECT c.name AS category_name, a.name AS agency_name, c.sla, c.status 
		FROM categories c
		JOIN agencies a ON c.agency_id = a.id;
	`
	
	var slas []model.Slas
	rows, err := pool.Query(ctx, sql)
	if err != nil {
		log.Println(err.Error())
		return []model.Slas{}, apierror.InternalServerErr 
	}

	defer rows.Close()

	for rows.Next() {
		var sla model.Slas

		if err := rows.Scan(&sla.Category, &sla.Agency, &sla.Sla, &sla.Status); err != nil {
			log.Println(err.Error())
			return []model.Slas{}, apierror.InternalServerErr
		}

		if err := rows.Err(); err != nil {
    	log.Println(err.Error())
    	return nil, apierror.InternalServerErr
		}

		slas = append(slas, sla)
	}
	return slas, nil
}

func (adr *AdminRepository) CreateAgency(
    ctx context.Context,
    pool DBTX,
    agencyReq dto.CreateAgencyReq,
) error {
    sql := `
        INSERT INTO agencies (
            email,
            name,
            hotline,
            jurisdiction,
            address,
            avg_response
        )
        VALUES ($1, $2, $3, $4, $5, $6);
    `

		args := []any{
			agencyReq.Email,
      agencyReq.Name,
      agencyReq.Hotline,
      agencyReq.Jurisdiction,
      agencyReq.Address,
      agencyReq.AvgResponse,
		}

    _, err := pool.Exec(
        ctx,
        sql,
        args...
    )

    if err != nil {
        log.Println(err.Error())
        return err
    }

    return nil
}

func (adr *AdminRepository) UpdateAgency(
    ctx context.Context,
    pool DBTX,
    id string,
    reqUpd dto.UpdateAgencyReq,
) error {
    sql := `
        UPDATE agencies
        SET
            email = $1,
            name = $2,
            hotline = $3,
            jurisdiction = $4,
            address = $5,
            avg_response = $6,
            updated_at = NOW()
        WHERE id = $7;
    `

		args := []any{
			reqUpd.Email,
      reqUpd.Name,
      reqUpd.Hotline,
      reqUpd.Jurisdiction,
      reqUpd.Address,
      reqUpd.AvgResponse,
      id,
		}

    tag, err := pool.Exec(
        ctx,
        sql,
        args...
    )
    if err != nil {
        log.Println(err.Error())
        return err
    }

    if tag.RowsAffected() == 0 {
        return apierror.ErrNotFound
    }

    return nil
}

func (adr *AdminRepository) GetAgencies(
    ctx context.Context,
    pool DBTX,
) ([]model.Agency, error) {
    sql := `
        SELECT
            a.id,
            a.email,
            a.name,
            a.hotline,
            a.jurisdiction,
            a.address,
            a.avg_response,
            COUNT(r.id) FILTER (
                WHERE r.report_status IN (
                    'in review',
                    'assigned',
                    'awaiting your info'
                )
            ) AS open_cases
        FROM agencies a
        LEFT JOIN categories c
            ON c.agency_id = a.id
        LEFT JOIN reports r
            ON r.category_id = c.id
        GROUP BY a.id
        ORDER BY a.created_at ASC;
    `

    agencies := make([]model.Agency, 0)

    rows, err := pool.Query(ctx, sql)
    if err != nil {
        log.Println(err.Error())
        return nil, apierror.InternalServerErr
    }
    defer rows.Close()

    for rows.Next() {
        var agency model.Agency

        err := rows.Scan(
            &agency.ID,
            &agency.Email,
            &agency.Name,
            &agency.Hotline,
            &agency.Jurisdiction,
            &agency.Address,
            &agency.AvgResponse,
            &agency.OpenCases,
        )
        if err != nil {
            log.Println(err.Error())
            return nil, apierror.InternalServerErr
        }

        agencies = append(agencies, agency)
    }

    if err := rows.Err(); err != nil {
        log.Println(err.Error())
        return nil, apierror.InternalServerErr
    }

    return agencies, nil
}
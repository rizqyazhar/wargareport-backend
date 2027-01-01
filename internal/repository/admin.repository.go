package repository

import (
	"context"
	"log"

	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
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
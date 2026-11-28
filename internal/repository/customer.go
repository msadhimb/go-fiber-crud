package repository

import (
	"context"
	"database/sql"
	"golang-mark-ii-fiber/domain"
	"time"
	"uuid"

	"github.com/doug-martin/goqu/v9"
)

type customerRepository struct {
	db *goqu.Database
}

func NewCustomer(con *sql.DB) domain.CustomerRepository {
	return &customerRepository{
		db: goqu.New("default",con),
	}
}


func (cr *customerRepository) FindAll(ctx context.Context) ([]domain.Customer,  error) {
	var customer []domain.Customer
	dataset := cr.db.From("customers").Where(goqu.C("deleted_at").IsNull())
	err := dataset.ScanStructsContext(ctx, &customer)
	if err != nil {
		return nil, err
	}
	return customer, nil
}

func (cr *customerRepository) FindById(ctx context.Context, id string) (*domain.Customer, error) {
	var customer domain.Customer
	dataset := cr.db.From("customers").Where(goqu.C("id").Eq(id), goqu.C("deleted_at").IsNull())
	found, err := dataset.ScanStructContext(ctx, &customer)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}
	return &customer, nil
}

func (cr *customerRepository) Create(ctx context.Context, c *domain.Customer) error {
	now := time.Now()
	if c.ID == "" {
		c.ID = uuid.New().String()
	}

	_, err := cr.db.Insert("customers").Rows(goqu.Record{
		"id": c.ID,
		"name": c.Name,
		"code": c.Code,
		"created_at": now,
		"updated_at": now,
	}).Executor().ExecContext(ctx)
	
	if err != nil {
		return err
	}
	return nil
}



func (cr *customerRepository) Update(ctx context.Context, c *domain.Customer, id string) error {	
	now := time.Now()
	_, err := cr.db.Update("customers").Set(goqu.Record{
		"id": c.ID,
		"name": c.Name,
		"code": c.Code,
    	"updated_at": now,
	}).Where(goqu.C("id").Eq(id)).Executor().ExecContext(ctx)

	if err != nil {
		return err
	}
	return nil
}

func (cr *customerRepository) Delete(ctx context.Context, id string) error {
	_, err := cr.db.Delete("customers").Where(goqu.C("id").Eq(id)).Executor().ExecContext(ctx)
	if err != nil {
		return err
	}
	return nil
}

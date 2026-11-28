package service

import (
	"context"
	"errors"
	"golang-mark-ii-fiber/domain"
	"golang-mark-ii-fiber/dto"
	"strings"
	"uuid"
)

type customerService struct {
	customerRepository domain.CustomerRepository
}

func NewCustomer(customerRepository domain.CustomerRepository) domain.CustomerService {
	return &customerService{
		customerRepository: customerRepository,
	}
}

func (cs customerService) Index(ctx context.Context) ([]dto.CustomerData, error) {
	customer, err := cs.customerRepository.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var customerData []dto.CustomerData
	for _, c := range customer {
		if c.DeletedAt.Valid {
			continue
		}
		customerData = append(customerData, dto.CustomerData{
			ID:    c.ID,
			Code:  c.Code,
			Name:  c.Name,
		})
	}

	return customerData, nil

}

func (cs customerService) Show(ctx context.Context, id string) (dto.CustomerData, error) {
	customer, err := cs.customerRepository.FindById(ctx, id)
	if err != nil {
		return dto.CustomerData{}, err
	}
	if customer == nil {
		return dto.CustomerData{}, errors.New("customer not found")
	}

	return dto.CustomerData{
		ID:   customer.ID,
		Code: customer.Code,
		Name: customer.Name,
	}, nil
}

func (cs customerService) Create(ctx context.Context, req *dto.UserRequest) (dto.CustomerData, error) {
	code := strings.TrimSpace(req.Code)
	name := strings.TrimSpace(req.Name)
	if code == "" || name == "" {
		return dto.CustomerData{}, domain.ErrValidation
	}

	c := &domain.Customer{Code: code, Name: name}
	if err := cs.customerRepository.Create(ctx, c); err != nil {

		return dto.CustomerData{}, err
	}

	return dto.CustomerData{
		ID:   c.ID,
		Code: c.Code,
		Name: c.Name,
	}, nil
}

func (cs customerService) Update(ctx context.Context, c *dto.UserRequest, id string) (dto.CustomerData,error)  {
	code := strings.TrimSpace(c.Code)
	name := strings.TrimSpace(c.Name)

	customUuid := id
	if _, err := uuid.Parse(customUuid); err != nil {
		customUuid = uuid.New().String()
	}

	
	customer, err := cs.customerRepository.FindById(ctx, id)
	if err != nil {
		return dto.CustomerData{}, err
	}
	if customer == nil {
		return dto.CustomerData{}, errors.New("customer not found")
	}
	customer.Code = code
	customer.Name = name
	customer.ID = customUuid
	if err := cs.customerRepository.Update(ctx, customer, id); err != nil {
		return dto.CustomerData{}, err
	}


	return dto.CustomerData{
		ID:   customer.ID,
		Code: customer.Code,
		Name: customer.Name,
	}, nil
}

func (cs customerService) Delete(ctx context.Context, id string) error {

	customer, err := cs.customerRepository.FindById(ctx, id)
	if err != nil {
		return err
	}
	if customer == nil {
		return errors.New("customer not found")
	}
	if err:= cs.customerRepository.Delete(ctx, id); err != nil {
		return err
	}
	return nil
}
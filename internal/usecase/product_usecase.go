package usecase

import (
	"marketplace-backend/internal/domain"
)

type productUsecase struct {
	repo domain.ProductRepository
}

// NewProductUsecase builds the product usecase.
func NewProductUsecase(repo domain.ProductRepository) domain.ProductUsecase {
	return &productUsecase{repo: repo}
}

func (u *productUsecase) Create(req domain.ProductRequest) (*domain.Product, error) {
	product := &domain.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		ImageURL:    req.ImageURL,
		Category:    req.Category,
	}
	if err := u.repo.Create(product); err != nil {
		return nil, err
	}
	return product, nil
}

func (u *productUsecase) List(filter domain.ProductFilter) ([]domain.Product, int64, error) {
	return u.repo.FindAll(filter)
}

func (u *productUsecase) Get(id uint) (*domain.Product, error) {
	return u.repo.FindByID(id)
}

func (u *productUsecase) Update(id uint, req domain.ProductRequest) (*domain.Product, error) {
	product, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	product.Name = req.Name
	product.Description = req.Description
	product.Price = req.Price
	product.Stock = req.Stock
	product.ImageURL = req.ImageURL
	product.Category = req.Category

	if err := u.repo.Update(product); err != nil {
		return nil, err
	}
	return product, nil
}

func (u *productUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}

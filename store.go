package main 

import "errors"


type ProductStore interface {
    GetAll() []Product
    GetByID(id int) (Product, error)
    Create(name string, price float64) Product
	Update(id int, name string, price float64) (Product, error)
	Delete(id int) error
}

type Store struct {
	products map[int]Product
	nextID int
}

func NewStore() *Store {
	return &Store{
		products: make(map[int]Product),
		nextID: 1,
	}
}

func (s *Store) GetAll() []Product {
	list := make([]Product, 0, len(s.products))
	for _, product := range s.products {
		list = append(list, product)
	}
	return list
}

func (s *Store) GetByID(id int) (Product, error) {
    p, ok := s.products[id]
	if !ok {
		return Product{}, errors.New("product not found")
	}
	return p, nil
}

func (s *Store) Create(new string, price float64) Product {
	p := Product{
		ID:    s.nextID,
		Name:  new,
		Price: price,
	}
	s.products[s.nextID] = p
	s.nextID++
	return p
}

func (s *Store) Update(id int, name string, price float64) (Product, error) {
	_, err := s.GetByID(id)
	if err != nil {
		return Product{}, err
	}
	updatedProduct := Product{
		ID:    id,
		Name:  name,
		Price: price,
	}
	s.products[id] = updatedProduct
	return updatedProduct, nil
}

func (s *Store) Delete(id int) error {
	if _, ok := s.products[id]; !ok {
		return errors.New("product not found")
	}
	delete(s.products, id)
	return nil
}


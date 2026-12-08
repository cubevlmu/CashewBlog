package service

import "math"

type PagedResult[T any] struct {
	Items      []T `json:"items"`
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalItems int `json:"totalItems"`
	TotalPages int `json:"totalPages"`
}

func NormalizePaging(page, pageSize, defaultSize, maxSize int) (int, int) {
	p := page
	if p < 1 {
		p = 1
	}
	ps := pageSize
	if ps < 1 {
		ps = defaultSize
	} else if maxSize > 0 && ps > maxSize {
		ps = maxSize
	}
	return p, ps
}

func NewPagedResult[T any](items []T, page, pageSize, totalItems int) PagedResult[T] {
	if items == nil {
		items = []T{}
	}
	totalPages := 0
	if pageSize > 0 && totalItems > 0 {
		totalPages = int(math.Ceil(float64(totalItems) / float64(pageSize)))
	}
	return PagedResult[T]{
		Items:      items,
		Page:       page,
		PageSize:   pageSize,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}
}

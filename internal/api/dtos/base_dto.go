package dtos

import "math"

// BaseResponse is the single shape every endpoint answers with, success or not.
type BaseResponse[T any] struct {
	Data    T           `json:"data"`
	Message string      `json:"message"`
	Meta    interface{} `json:"meta,omitempty"`
}

func NewResponse[T any](data T, message string, meta interface{}) BaseResponse[T] {
	return BaseResponse[T]{
		Data:    data,
		Message: message,
		Meta:    meta,
	}
}

// PaginationMeta travels in the envelope's meta field on every paged listing.
type PaginationMeta struct {
	Total       int64 `json:"total"`
	PerPage     int   `json:"per_page"`
	CurrentPage int   `json:"current_page"`
	LastPage    int   `json:"last_page"`
	From        int   `json:"from"`
	To          int   `json:"to"`
}

// Paging is what a client asks for. Zero values mean "everything", which keeps
// existing callers working: a listing only pages when it is asked to.
type Paging struct {
	Page    int
	PerPage int
}

const (
	// DefaultPerPage applies when a client asks for a page but not a size.
	DefaultPerPage = 25
	// MaxPerPage caps what a client can request in one call.
	MaxPerPage = 200
)

// Enabled reports whether the caller actually asked for pagination.
func (p Paging) Enabled() bool {
	return p.Page > 0 || p.PerPage > 0
}

// Normalized clamps the request into something the database can serve.
func (p Paging) Normalized() Paging {
	page, perPage := p.Page, p.PerPage
	if page < 1 {
		page = 1
	}
	switch {
	case perPage < 1:
		perPage = DefaultPerPage
	case perPage > MaxPerPage:
		perPage = MaxPerPage
	}
	return Paging{Page: page, PerPage: perPage}
}

// Offset is the row to start at.
func (p Paging) Offset() int {
	n := p.Normalized()
	return (n.Page - 1) * n.PerPage
}

// MetaFor builds the meta block for a page of results.
func (p Paging) MetaFor(total int64, returned int) PaginationMeta {
	n := p.Normalized()

	lastPage := int(math.Ceil(float64(total) / float64(n.PerPage)))
	if lastPage < 1 {
		lastPage = 1
	}

	from, to := 0, 0
	if returned > 0 {
		from = p.Offset() + 1
		to = from + returned - 1
	}

	return PaginationMeta{
		Total:       total,
		PerPage:     n.PerPage,
		CurrentPage: n.Page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}
}

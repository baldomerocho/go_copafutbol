package handlers

import (
	"strconv"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

// pagingFrom reads ?page and ?per_page. Both absent means the caller wants the
// whole list, so existing clients keep working unchanged.
func pagingFrom(c echo.Context) dtos.Paging {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	return dtos.Paging{Page: page, PerPage: perPage}
}

// applyPaging counts the matching rows and narrows the query to one page. The
// count runs against the same filters but without ordering or preloads, so it
// stays cheap. Returns the meta block, or nil when the caller did not page.
func applyPaging(query *gorm.DB, model any, paging dtos.Paging) (*gorm.DB, *dtos.PaginationMeta, error) {
	if !paging.Enabled() {
		return query, nil, nil
	}

	var total int64
	if err := query.Session(&gorm.Session{}).Model(model).Count(&total).Error; err != nil {
		return query, nil, err
	}

	normalized := paging.Normalized()
	meta := paging.MetaFor(total, 0)

	return query.Offset(paging.Offset()).Limit(normalized.PerPage), &meta, nil
}

// finishPaging fills in the row range once the page has actually been read.
func finishPaging(meta *dtos.PaginationMeta, paging dtos.Paging, returned int) any {
	if meta == nil {
		return nil
	}
	filled := paging.MetaFor(meta.Total, returned)
	return filled
}

package controller

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"search-service/services"
	"search-service/utils"
)

// Search finds products, 15 per page: GET /search. Anyone may search.
//
//	?q=running shoes   words to find in the name or description
//	?category_id=3     only this category
//	?min_price=10      price at least
//	?max_price=99.99   price at most
//	?sort=relevance    (default) | price_asc | price_desc | newest
//	?page=2
func Search(r *web.Request) *web.Response {
	query := r.URL.Query()
	f := services.Filters{
		Query: strings.TrimSpace(query.Get("q")),
		Sort:  services.Sort(query.Get("sort")),
	}
	if len(f.Query) > 200 {
		return invalid("q may be at most 200 characters.")
	}
	switch f.Sort {
	case "", services.SortRelevance, services.SortPriceAsc, services.SortPriceDesc, services.SortNewest:
	default:
		return invalid("sort must be relevance, price_asc, price_desc or newest.")
	}
	if raw := query.Get("category_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return invalid("category_id must be a positive whole number.")
		}
		f.CategoryID = &id
	}
	var ok bool
	if f.MinPrice, ok = price(query.Get("min_price")); !ok {
		return invalid("min_price must be a number of at least 0.")
	}
	if f.MaxPrice, ok = price(query.Get("max_price")); !ok {
		return invalid("max_price must be a number of at least 0.")
	}

	results, err := services.From(r).Search.Search(r, f, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(results)
}

// price reads an optional price; ok is false when it isn't a valid one.
func price(raw string) (*numeric.Decimal, bool) {
	if raw == "" {
		return nil, true
	}
	value, err := numeric.Parse(raw)
	if err != nil || value.Cmp(numeric.FromInt(0)) < 0 {
		return nil, false
	}

	return &value, true
}

func invalid(message string) *web.Response {
	return utils.Message(http.StatusUnprocessableEntity, message)
}

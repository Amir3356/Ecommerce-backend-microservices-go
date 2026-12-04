package services

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"
	"go.laravel.com/search"

	"search-service/models"
	"search-service/repository"
)

// Sort orders search results.
type Sort string

const (
	// SortRelevance puts the best matches for ?q= first, or the newest
	// products first when there is no ?q=.
	SortRelevance Sort = "relevance"
	SortPriceAsc  Sort = "price_asc"
	SortPriceDesc Sort = "price_desc"
	SortNewest    Sort = "newest"
)

// Filters are the options of GET /search.
type Filters struct {
	Query      string
	CategoryID *int64
	MinPrice   *numeric.Decimal
	MaxPrice   *numeric.Decimal
	Sort       Sort
}

// reindexBatch is how many products search:reindex reads and writes at once.
const reindexBatch = 100

// SearchService searches the catalogue and keeps search-service's copy of
// it in step with product-service.
type SearchService struct {
	repo    *repository.ProductRepository
	catalog *CatalogClient
}

func NewSearchService(repo *repository.ProductRepository, catalog *CatalogClient) *SearchService {
	return &SearchService{repo: repo, catalog: catalog}
}

// Search finds products. ?q= runs a Postgres full-text search of name and
// description through their GIN index; the filters and sorts use the
// B-tree indexes on category_id, price and created_at.
func (s *SearchService) Search(ctx context.Context, f Filters, page pagination.Page) (*pagination.Paginator[models.Product], error) {
	q := search.Query[models.Product](f.Query)
	if f.CategoryID != nil {
		q = q.WhereEq("category_id", *f.CategoryID)
	}
	if f.MinPrice != nil {
		q = q.WhereGe("price", *f.MinPrice)
	}
	if f.MaxPrice != nil {
		q = q.WhereLe("price", *f.MaxPrice)
	}

	switch f.Sort {
	case SortPriceAsc:
		q = q.OrderBy("price")
	case SortPriceDesc:
		q = q.OrderByDesc("price")
	case SortNewest:
		q = q.Latest("created_at")
	default:
		// With ?q=, Laravel orders by full-text relevance (ts_rank) when no
		// other order is given. Without it, there's nothing to rank.
		if f.Query == "" {
			q = q.Latest("created_at")
		}
	}

	return q.Paginate(ctx, page)
}

// Sync stores product-service's latest version of a product.
func (s *SearchService) Sync(ctx context.Context, product models.Product) error {
	return s.repo.Upsert(ctx, []models.Product{product}, date.Now(ctx))
}

// Remove drops a product that product-service deleted.
func (s *SearchService) Remove(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

// Reindex copies the whole catalogue from product-service, 100 products
// per request and per INSERT, then removes the products it no longer has.
// It returns how many products it copied and removed.
func (s *SearchService) Reindex(ctx context.Context) (int, int64, error) {
	started := date.Now(ctx)
	copied := 0
	for after := int64(0); ; {
		products, next, err := s.catalog.After(ctx, after, reindexBatch)
		if err != nil {
			return copied, 0, err
		}
		if err := s.repo.Upsert(ctx, products, date.Now(ctx)); err != nil {
			return copied, 0, err
		}
		copied += len(products)
		if next == 0 {
			break
		}
		after = next
	}

	removed, err := s.repo.DeleteSyncedBefore(ctx, started)

	return copied, removed, err
}

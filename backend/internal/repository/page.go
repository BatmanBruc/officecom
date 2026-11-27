package repository

const (
	defaultPageLimit = 20
	maxPageLimit     = 100
)

// normalize приводит пагинацию к безопасным значениям.
func (p Page) normalize() (limit, offset int) {
	limit = p.Limit
	if limit <= 0 {
		limit = defaultPageLimit
	}
	if limit > maxPageLimit {
		limit = maxPageLimit
	}

	offset = p.Offset
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

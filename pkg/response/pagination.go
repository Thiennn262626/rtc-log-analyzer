package response

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

// ParsePagination extracts limit and offset query parameters with safe defaults.
func ParsePagination(c fiber.Ctx) (int64, int64) {
	limit, err := strconv.ParseInt(c.Query("limit", "20"), 10, 64)
	if err != nil || limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, err := strconv.ParseInt(c.Query("offset", "0"), 10, 64)
	if err != nil || offset < 0 {
		offset = 0
	}
	return limit, offset
}

package response

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ParsePaginationQuery membaca dan memvalidasi parameter query page & limit (bilangan bulat positif).
func ParsePaginationQuery(c *gin.Context, defaultLimit int) (int, int, error) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", strconv.Itoa(defaultLimit))

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		return 0, 0, errors.New("parameter page harus berupa angka positif")
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		return 0, 0, errors.New("parameter limit harus berupa angka positif")
	}

	return page, limit, nil
}

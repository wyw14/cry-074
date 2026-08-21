package httptransport

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-074/internal/application"
)

func pageRequest(c *gin.Context, filterNames ...string) application.PageRequest {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filters := make(map[string]string)
	for _, name := range filterNames {
		if value := strings.TrimSpace(c.Query(name)); value != "" {
			filters[name] = value
		}
	}
	return application.PageRequest{
		Page: page, PageSize: pageSize, Sort: strings.TrimSpace(c.DefaultQuery("sort", "updated_at")),
		Direction: strings.ToLower(strings.TrimSpace(c.DefaultQuery("direction", "desc"))), Filters: filters,
	}
}

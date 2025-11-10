package helper

import (
	"net"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
)

type PaginationRequest struct {
	Page          int    `json:"page" form:"page" query:"page"`
	PageSize      int    `json:"page_size" form:"page_size" query:"page_size"`
	SearchColumns string `json:"search_columns" form:"search_columns" query:"search_columns"`
	SearchValue   string `json:"search_value" form:"search_value" query:"search_value"`
	FilterColumns string `json:"filter_columns" form:"filter_columns" query:"filter_columns"`
	FilterValue   string `json:"filter_value" form:"filter_value" query:"filter_value"`
	Sort          string `json:"sort" form:"sort" query:"sort"`
	Order         string `json:"order" form:"order" query:"order"`
}

func ValidateStore[T any](request T) map[string][]string {
	validator := validator.New()
	errorBag := make(map[string][]string)

	if err := validator.Struct(request); err != nil {
		errorBag = GetErrorValidation(err)
	}

	return errorBag
}

func Transport() *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   60 * time.Second,
			KeepAlive: 60 * time.Second,
		}).DialContext,
		MaxIdleConns:        50,
		MaxIdleConnsPerHost: 50,
		TLSHandshakeTimeout: 60 * time.Second,
	}
}

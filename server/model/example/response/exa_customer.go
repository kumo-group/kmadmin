package response

import "github.com/kumo-group/kmadmin/model/example"

type ExaCustomerResponse struct {
	Customer example.ExaCustomer `json:"customer"`
}

// DO NOT EDIT LOCAL SDK - USE v3 okta-sdk-golang FOR API CALLS THAT DO NOT EXIST IN LOCAL SDK
package sdk

import (
	"context"
	"fmt"
	"net/http"
)

type CustomRoleBinding struct {
	Id    string      `json:"id,omitempty"`
	Links interface{} `json:"_links,omitempty"`
}

func (m *APISupplement) GetResourceSetBinding(ctx context.Context, resourceSetID, customRoleID string) (*CustomRoleBinding, *Response, error) {
	url := fmt.Sprintf("/api/v1/iam/resource-sets/%s/bindings/%s", resourceSetID, customRoleID)
	re := m.cloneRequestExecutor()
	req, err := re.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	var customRoleBinding *CustomRoleBinding
	resp, err := re.Do(ctx, req, &customRoleBinding)
	if err != nil {
		return nil, resp, err
	}
	return customRoleBinding, resp, nil
}

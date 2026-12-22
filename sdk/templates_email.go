// DO NOT EDIT LOCAL SDK - USE v3 okta-sdk-golang FOR API CALLS THAT DO NOT EXIST IN LOCAL SDK
package sdk

import (
	"context"
	"fmt"
	"net/http"
)

// TODO deprecated
type (
	SdkEmailTemplate struct {
		Id              string                          `json:"id,omitempty"`
		Name            string                          `json:"name,omitempty"`
		Type            string                          `json:"type,omitempty"`
		DefaultLanguage string                          `json:"defaultLanguage,omitempty"`
		Subject         string                          `json:"subject,omitempty"`
		Template        string                          `json:"template,omitempty"`
		Translations    map[string]*SdkEmailTranslation `json:"translations,omitempty"`
	}

	SdkEmailTranslation struct {
		Subject  string `json:"subject,omitempty"`
		Template string `json:"template,omitempty"`
	}
)

func (m *APISupplement) GetEmailTemplate(ctx context.Context, id string) (*SdkEmailTemplate, *Response, error) {
	url := fmt.Sprintf("/api/v1/templates/emails/%s", id)
	req, err := m.RequestExecutor.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	var temp *SdkEmailTemplate
	resp, err := m.RequestExecutor.Do(ctx, req, &temp)
	if err != nil {
		return nil, resp, err
	}
	return temp, resp, err
}

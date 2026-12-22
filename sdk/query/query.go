// DO NOT EDIT LOCAL SDK - USE v3 okta-sdk-golang FOR API CALLS THAT DO NOT EXIST IN LOCAL SDK
package query

import (
	"net/url"
	"strconv"
)

type Params struct {
	Q                    string      `json:"q,omitempty"`
	After                string      `json:"after,omitempty"`
	Limit                int64       `json:"limit,omitempty"`
	Filter               string      `json:"filter,omitempty"`
	Expand               string      `json:"expand,omitempty"`
	IncludeNonDeleted    *bool       `json:"includeNonDeleted,omitempty"`
	Activate             *bool       `json:"activate,omitempty"`
	ValidityYears        int64       `json:"validityYears,omitempty"`
	TargetAid            string      `json:"targetAid,omitempty"`
	Kid                  string      `json:"kid,omitempty"`
	QueryScope           string      `json:"query_scope,omitempty"`
	SendEmail            *bool       `json:"sendEmail,omitempty"`
	Cursor               string      `json:"cursor,omitempty"`
	Mode                 string      `json:"mode,omitempty"`
	Search               string      `json:"search,omitempty"`
	RemoveUsers          *bool       `json:"removeUsers,omitempty"`
	DisableNotifications *bool       `json:"disableNotifications,omitempty"`
	Type                 string      `json:"type,omitempty"`
	TargetIdpId          string      `json:"targetIdpId,omitempty"`
	Since                string      `json:"since,omitempty"`
	Until                string      `json:"until,omitempty"`
	SortOrder            string      `json:"sortOrder,omitempty"`
	SourceId             string      `json:"sourceId,omitempty"`
	TargetId             string      `json:"targetId,omitempty"`
	Status               string      `json:"status,omitempty"`
	TemplateType         string      `json:"templateType,omitempty"`
	SortBy               string      `json:"sortBy,omitempty"`
	Provider             interface{} `json:"provider,omitempty"`
	NextLogin            string      `json:"nextLogin,omitempty"`
	Strict               *bool       `json:"strict,omitempty"`
	UpdatePhone          *bool       `json:"updatePhone,omitempty"`
	TemplateId           string      `json:"templateId,omitempty"`
	TokenLifetimeSeconds int64       `json:"tokenLifetimeSeconds,omitempty"`
	ScopeId              string      `json:"scopeId,omitempty"`
	OauthTokens          *bool       `json:"oauthTokens,omitempty"`
}

func NewQueryParams(paramOpt ...ParamOptions) *Params {
	p := &Params{}

	for _, par := range paramOpt {
		par(p)
	}

	return p
}

type ParamOptions func(*Params)

func WithActivate(queryActivate bool) ParamOptions {
	return func(p *Params) {
		b := new(bool)
		*b = queryActivate
		p.Activate = b
	}
}

func WithType(queryType string) ParamOptions {
	return func(p *Params) {
		p.Type = queryType
	}
}

func (p *Params) String() string {
	qs := url.Values{}

	if p.Q != "" {
		qs.Add(`q`, p.Q)
	}
	if p.After != "" {
		qs.Add(`after`, p.After)
	}
	if p.Limit != 0 {
		qs.Add(`limit`, strconv.FormatInt(p.Limit, 10))
	}
	if p.Filter != "" {
		qs.Add(`filter`, p.Filter)
	}
	if p.Expand != "" {
		qs.Add(`expand`, p.Expand)
	}
	if p.IncludeNonDeleted != nil {
		qs.Add(`includeNonDeleted`, strconv.FormatBool(*p.IncludeNonDeleted))
	}
	if p.Activate != nil {
		qs.Add(`activate`, strconv.FormatBool(*p.Activate))
	}
	if p.ValidityYears != 0 {
		qs.Add(`validityYears`, strconv.FormatInt(p.ValidityYears, 10))
	}
	if p.TargetAid != "" {
		qs.Add(`targetAid`, p.TargetAid)
	}
	if p.Kid != "" {
		qs.Add(`kid`, p.Kid)
	}
	if p.QueryScope != "" {
		qs.Add(`query_scope`, p.QueryScope)
	}
	if p.SendEmail != nil {
		qs.Add(`sendEmail`, strconv.FormatBool(*p.SendEmail))
	}
	if p.Cursor != "" {
		qs.Add(`cursor`, p.Cursor)
	}
	if p.Mode != "" {
		qs.Add(`mode`, p.Mode)
	}
	if p.Search != "" {
		qs.Add(`search`, p.Search)
	}
	if p.RemoveUsers != nil {
		qs.Add(`removeUsers`, strconv.FormatBool(*p.RemoveUsers))
	}
	if p.DisableNotifications != nil {
		qs.Add(`disableNotifications`, strconv.FormatBool(*p.DisableNotifications))
	}
	if p.Type != "" {
		qs.Add(`type`, p.Type)
	}
	if p.TargetIdpId != "" {
		qs.Add(`targetIdpId`, p.TargetIdpId)
	}
	if p.Since != "" {
		qs.Add(`since`, p.Since)
	}
	if p.Until != "" {
		qs.Add(`until`, p.Until)
	}
	if p.SortOrder != "" {
		qs.Add(`sortOrder`, p.SortOrder)
	}
	if p.SourceId != "" {
		qs.Add(`sourceId`, p.SourceId)
	}
	if p.TargetId != "" {
		qs.Add(`targetId`, p.TargetId)
	}
	if p.Status != "" {
		qs.Add(`status`, p.Status)
	}
	if p.TemplateType != "" {
		qs.Add(`templateType`, p.TemplateType)
	}
	if p.SortBy != "" {
		qs.Add(`sortBy`, p.SortBy)
	}
	if p.Provider != nil {
		if b, ok := p.Provider.(bool); ok {
			qs.Add(`provider`, strconv.FormatBool(b))
		} else {
			qs.Add(`provider`, p.Provider.(string))
		}
	}
	if p.NextLogin != "" {
		qs.Add(`nextLogin`, p.NextLogin)
	}
	if p.Strict != nil {
		qs.Add(`strict`, strconv.FormatBool(*p.Strict))
	}
	if p.UpdatePhone != nil {
		qs.Add(`updatePhone`, strconv.FormatBool(*p.UpdatePhone))
	}
	if p.TemplateId != "" {
		qs.Add(`templateId`, p.TemplateId)
	}
	if p.TokenLifetimeSeconds != 0 {
		qs.Add(`tokenLifetimeSeconds`, strconv.FormatInt(p.TokenLifetimeSeconds, 10))
	}
	if p.ScopeId != "" {
		qs.Add(`scopeId`, p.ScopeId)
	}
	if p.OauthTokens != nil {
		qs.Add(`oauthTokens`, strconv.FormatBool(*p.OauthTokens))
	}

	if len(qs) != 0 {
		return "?" + qs.Encode()
	}
	return ""
}

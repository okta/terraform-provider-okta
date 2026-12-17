// DO NOT EDIT LOCAL SDK - USE v3 okta-sdk-golang FOR API CALLS THAT DO NOT EXIST IN LOCAL SDK
package sdk

import "encoding/json"

type AuthenticatorSettings struct {
	AllowedFor                string                      `json:"allowedFor,omitempty"`
	AppInstanceId             string                      `json:"appInstanceId,omitempty"`
	ChannelBinding            *ChannelBinding             `json:"channelBinding,omitempty"`
	Compliance                *Compliance                 `json:"compliance,omitempty"`
	TokenLifetimeInMinutes    int64                       `json:"-"`
	TokenLifetimeInMinutesPtr *int64                      `json:"tokenLifetimeInMinutes,omitempty"`
	TokenSettings             *AuthenticatorTokenSettings `json:"tokenSettings,omitempty"`
	UserVerification          string                      `json:"userVerification,omitempty"`
	EnrollmentSecurityLevel   string                      `json:"enrollmentSecurityLevel,omitempty"`
	UserVerificationMethods   []string                    `json:"userVerificationMethods,omitempty"`
	// AdditionalProperties holds settings keys that are not modelled above so
	// they survive a round-trip through the SDK. The authenticator PUT replaces
	// the whole settings object, so dropping unknown keys would reset them to
	// their defaults server-side.
	AdditionalProperties map[string]any `json:"-"`
}

// AuthenticatorTokenSettings configures the OTP sent by the email
// authenticator (requires the CONFIGURABLE_EMAIL_OTP feature).
type AuthenticatorTokenSettings struct {
	CharacterSet string `json:"characterSet,omitempty"`
	CodeLength   *int64 `json:"codeLength,omitempty"`
}

// authenticatorSettingsKnownKeys are the JSON keys modelled by
// AuthenticatorSettings; everything else goes to AdditionalProperties.
var authenticatorSettingsKnownKeys = []string{
	"allowedFor",
	"appInstanceId",
	"channelBinding",
	"compliance",
	"tokenLifetimeInMinutes",
	"tokenSettings",
	"userVerification",
	"enrollmentSecurityLevel",
	"userVerificationMethods",
}

// MarshalJSON emits known fields plus any extra fields stored in AdditionalProperties.
func (a *AuthenticatorSettings) MarshalJSON() ([]byte, error) {
	type Alias AuthenticatorSettings
	type local struct {
		*Alias
	}
	result := local{Alias: (*Alias)(a)}
	if a.TokenLifetimeInMinutes != 0 {
		result.TokenLifetimeInMinutesPtr = Int64Ptr(a.TokenLifetimeInMinutes)
	}
	b, err := json.Marshal(&result)
	if err != nil {
		return nil, err
	}
	if len(a.AdditionalProperties) == 0 {
		return b, nil
	}
	merged := map[string]any{}
	if err := json.Unmarshal(b, &merged); err != nil {
		return nil, err
	}
	for k, v := range a.AdditionalProperties {
		// known fields take precedence over a stray duplicate key
		if _, ok := merged[k]; !ok {
			merged[k] = v
		}
	}
	return json.Marshal(merged)
}

// UnmarshalJSON captures all fields, including any not modelled in the struct,
// into AdditionalProperties so they survive a round-trip through the SDK.
func (a *AuthenticatorSettings) UnmarshalJSON(data []byte) error {
	type Alias AuthenticatorSettings

	result := &struct {
		*Alias
	}{
		Alias: (*Alias)(a),
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return err
	}
	if result.TokenLifetimeInMinutesPtr != nil {
		a.TokenLifetimeInMinutes = *result.TokenLifetimeInMinutesPtr
		a.TokenLifetimeInMinutesPtr = result.TokenLifetimeInMinutesPtr
	}

	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, k := range authenticatorSettingsKnownKeys {
		delete(all, k)
	}
	a.AdditionalProperties = nil
	if len(all) > 0 {
		a.AdditionalProperties = make(map[string]any, len(all))
		for k, v := range all {
			var val any
			if err := json.Unmarshal(v, &val); err != nil {
				return err
			}
			a.AdditionalProperties[k] = val
		}
	}
	return nil
}

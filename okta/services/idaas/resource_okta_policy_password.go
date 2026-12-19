package idaas

import (
	"context"
	"slices"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	v6okta "github.com/okta/okta-sdk-golang/v6/okta"
	"github.com/okta/terraform-provider-okta/okta/utils"
)

func resourcePolicyPassword() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourcePolicyPasswordCreate,
		ReadContext:   resourcePolicyPasswordRead,
		UpdateContext: resourcePolicyPasswordUpdate,
		DeleteContext: resourcePolicyPasswordDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Description: "Creates a Password Policy. This resource allows you to create and configure a Password Policy.",
		Schema: buildPolicySchema(map[string]*schema.Schema{
			"auth_provider": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Authentication Provider: `OKTA`, `ACTIVE_DIRECTORY` or `LDAP`. Default: `OKTA`",
				Default:     "OKTA",
			},
			"password_min_length": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Minimum password length. Default: `8`",
				Default:     8,
			},
			"password_min_lowercase": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "If a password must contain at least one lower case letter: 0 = no, 1 = yes. Default: `1`",
				Default:     1,
			},
			"password_min_uppercase": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "If a password must contain at least one upper case letter: 0 = no, 1 = yes. Default: `1`",
				Default:     1,
			},
			"password_min_number": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "If a password must contain at least one number: 0 = no, 1 = yes. Default: `1`",
				Default:     1,
			},
			"password_min_symbol": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "If a password must contain at least one symbol (!@#$%^&*): 0 = no, 1 = yes. Default: `0`",
				Default:     0,
			},
			"password_max_consecutive_repeating_characters": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntBetween(1, 72),
				Description:  "Maximum number of consecutive repeating characters allowed in a password. Valid values: 1 through 72. Only available on Okta Identity Engine orgs with the feature enabled.",
			},
			"password_oel_statement": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "An Okta Expression Language expression that blocks a word from being used in a password, e.g. `password.value.contains('Word1') OR password.value.contains('Word2')`. Only available on Okta Identity Engine orgs with the feature enabled.",
			},
			"password_exclude_username": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "If the user name must be excluded from the password. Default: `true`",
			},
			"password_exclude_first_name": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "User firstName attribute must be excluded from the password",
			},
			"password_exclude_last_name": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "User lastName attribute must be excluded from the password",
			},
			"password_dictionary_lookup": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Check Passwords Against Common Password Dictionary. Default: `false`",
				Default:     false,
			},
			"password_max_age_days": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Length in days a password is valid before expiry: 0 = no limit. Default: `0`",
				Default:     0,
			},
			"password_expire_warn_days": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Length in days a user will be warned before password expiry: 0 = no warning. Default: `0`",
				Default:     0,
			},
			"password_min_age_minutes": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Minimum time interval in minutes between password changes: 0 = no limit. Default: `0`",
				Default:     0,
			},
			"password_history_count": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Number of distinct passwords that must be created before they can be reused: 0 = none. Default: `0`",
				Default:     0,
			},
			"password_max_lockout_attempts": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Number of unsuccessful login attempts allowed before lockout: 0 = no limit. Default: `10`",
				Default:     10,
			},
			"password_auto_unlock_minutes": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Number of minutes before a locked account is unlocked: 0 = no limit. Default: `0`",
				Default:     0,
			},
			"password_show_lockout_failures": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "If a user should be informed when their account is locked. Default: `false`",
			},
			"password_lockout_notification_channels": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "Notification channels to use to notify a user when their account has been locked.",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"question_min_length": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Min length of the password recovery question answer. Default: `4`",
				Default:     4,
			},
			"email_recovery": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Enable or disable email password recovery: `ACTIVE` or `INACTIVE`. Default: `ACTIVE`",
				Default:     StatusActive,
			},
			"recovery_email_token": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Lifetime in minutes of the recovery email token. Default: `60`",
				Default:     60,
			},
			"sms_recovery": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Enable or disable SMS password recovery: `ACTIVE` or `INACTIVE`. Default: `INACTIVE`",
				Default:     StatusInactive,
			},
			"question_recovery": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Enable or disable security question password recovery: `ACTIVE` or `INACTIVE`. Default: `ACTIVE`",
				Default:     StatusActive,
			},
			"call_recovery": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Enable or disable voice call recovery: `ACTIVE` or `INACTIVE`. Default: `INACTIVE`",
				Default:     StatusInactive,
			},
			"skip_unlock": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "When an Active Directory user is locked out of Okta, the Okta unlock operation should also attempt to unlock the user's Windows account. Default: `false`",
				Default:     false,
			},
			"breached_password_expire_after_days": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Number of days after a breached password is detected before the user's password expires. Valid values: 0 through 10. If set to 0, expiry is immediate. Only applicable when `breached_password_logout_enabled` is `true`.",
				Default:     0,
			},
			"breached_password_logout_enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "If `true`, the user's sessions are terminated immediately when their credentials are detected as part of a breach. Requires `breached_password_expire_after_days` to also be configured. Default: `false`",
				Default:     false,
			},
			"breached_password_delegated_workflow_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The ID of the workflow to run when a breached password is found during a sign-in attempt.",
			},
		}),
	}
}

func resourcePolicyPasswordCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if _, err := createPolicyV6(ctx, d, meta, buildPasswordPolicy(d)); err != nil {
		return diag.Errorf("failed to create password policy: %v", err)
	}
	return resourcePolicyPasswordRead(ctx, d, meta)
}

func resourcePolicyPasswordRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	policy, err := getPolicyV6(ctx, d, meta)
	if err != nil {
		return diag.Errorf("failed to get password policy: %v", err)
	}
	if policy == nil {
		return nil
	}

	if policy.Conditions != nil && policy.Conditions.AuthProvider != nil && policy.Conditions.AuthProvider.GetProvider() != "" {
		_ = d.Set("auth_provider", policy.Conditions.AuthProvider.GetProvider())
	}

	var pw *v6okta.PasswordPolicyPasswordSettings
	var factors *v6okta.PasswordPolicyRecoveryFactors
	if policy.Settings != nil && policy.Settings.Password != nil {
		pw = policy.Settings.Password
	}
	if policy.Settings != nil && policy.Settings.Recovery != nil {
		factors = policy.Settings.Recovery.Factors
	}
	if pw != nil && pw.Lockout != nil {
		if err := d.Set("password_lockout_notification_channels", utils.ConvertStringSliceToSet(pw.Lockout.UserLockoutNotificationChannels)); err != nil {
			return diag.Errorf("error setting notification channels for resource %s: %v", d.Id(), err)
		}
	}
	if pw != nil && pw.Complexity != nil {
		if pw.Complexity.MinLength != nil {
			_ = d.Set("password_min_length", int(*pw.Complexity.MinLength))
		}
		if pw.Complexity.MinLowerCase != nil {
			_ = d.Set("password_min_lowercase", int(*pw.Complexity.MinLowerCase))
		}
		if pw.Complexity.MinUpperCase != nil {
			_ = d.Set("password_min_uppercase", int(*pw.Complexity.MinUpperCase))
		}
		if pw.Complexity.MinNumber != nil {
			_ = d.Set("password_min_number", int(*pw.Complexity.MinNumber))
		}
		if pw.Complexity.MinSymbol != nil {
			_ = d.Set("password_min_symbol", int(*pw.Complexity.MinSymbol))
		}
		if pw.Complexity.ExcludeUsername != nil {
			_ = d.Set("password_exclude_username", pw.Complexity.ExcludeUsername)
		}
		if pw.Complexity.Dictionary != nil && pw.Complexity.Dictionary.Common != nil {
			_ = d.Set("password_dictionary_lookup", pw.Complexity.Dictionary.Common.GetExclude())
		}
	}
	if pw != nil && pw.Age != nil {
		if pw.Age.MaxAgeDays != nil {
			_ = d.Set("password_max_age_days", int(*pw.Age.MaxAgeDays))
		}
		if pw.Age.ExpireWarnDays != nil {
			_ = d.Set("password_expire_warn_days", int(*pw.Age.ExpireWarnDays))
		}
		if pw.Age.MinAgeMinutes != nil {
			_ = d.Set("password_min_age_minutes", int(*pw.Age.MinAgeMinutes))
		}
		if pw.Age.HistoryCount != nil {
			_ = d.Set("password_history_count", int(*pw.Age.HistoryCount))
		}
	}
	if pw != nil && pw.Lockout != nil {
		if pw.Lockout.MaxAttempts != nil {
			_ = d.Set("password_max_lockout_attempts", int(*pw.Lockout.MaxAttempts))
		}
		if pw.Lockout.AutoUnlockMinutes != nil {
			_ = d.Set("password_auto_unlock_minutes", int(*pw.Lockout.AutoUnlockMinutes))
		}
		if pw.Lockout.ShowLockoutFailures != nil {
			_ = d.Set("password_show_lockout_failures", pw.Lockout.ShowLockoutFailures)
		}
	}
	if factors != nil && factors.RecoveryQuestion != nil && factors.RecoveryQuestion.Properties != nil &&
		factors.RecoveryQuestion.Properties.Complexity != nil && factors.RecoveryQuestion.Properties.Complexity.MinLength != nil {
		_ = d.Set("question_min_length", int(*factors.RecoveryQuestion.Properties.Complexity.MinLength))
	}
	if factors != nil && factors.OktaEmail != nil && factors.OktaEmail.Properties != nil &&
		factors.OktaEmail.Properties.RecoveryToken != nil && factors.OktaEmail.Properties.RecoveryToken.TokenLifetimeMinutes != nil {
		_ = d.Set("recovery_email_token", int(*factors.OktaEmail.Properties.RecoveryToken.TokenLifetimeMinutes))
	}
	if factors != nil && factors.OktaSms != nil {
		_ = d.Set("sms_recovery", factors.OktaSms.GetStatus())
	}
	if factors != nil && factors.OktaEmail != nil {
		_ = d.Set("email_recovery", factors.OktaEmail.GetStatus())
	}
	if factors != nil && factors.RecoveryQuestion != nil {
		_ = d.Set("question_recovery", factors.RecoveryQuestion.GetStatus())
	}
	if factors != nil && factors.OktaCall != nil {
		_ = d.Set("call_recovery", factors.OktaCall.GetStatus())
	}
	if policy.Settings != nil && policy.Settings.Delegation != nil && policy.Settings.Delegation.Options != nil && policy.Settings.Delegation.Options.SkipUnlock != nil {
		_ = d.Set("skip_unlock", policy.Settings.Delegation.Options.SkipUnlock)
	}
	if pw != nil && pw.Complexity != nil {
		setPasswordExcludedAttrs(d, pw.Complexity.ExcludeAttributes)
	}
	if err := syncPolicyFromUpstreamV6(d, policy); err != nil {
		return diag.Errorf("failed to sync password policy: %v", err)
	}
	if pw != nil && pw.Complexity != nil {
		setPasswordComplexityExtras(d, pw.Complexity)
	}
	if pw != nil && pw.BreachedProtection != nil {
		bp := pw.BreachedProtection
		if bp.HasExpireAfterDays() {
			_ = d.Set("breached_password_expire_after_days", int(bp.GetExpireAfterDays()))
		}
		if bp.HasLogoutEnabled() {
			_ = d.Set("breached_password_logout_enabled", bp.GetLogoutEnabled())
		}
		if bp.HasDelegatedWorkflowId() {
			_ = d.Set("breached_password_delegated_workflow_id", bp.GetDelegatedWorkflowId())
		}
	}
	return nil
}

func resourcePolicyPasswordUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if err := ensureNotDefaultPolicy(d); err != nil {
		return diag.FromErr(err)
	}
	if _, err := replacePolicyV6(ctx, d, meta, buildPasswordPolicy(d)); err != nil {
		return diag.Errorf("failed to update password policy: %v", err)
	}
	return resourcePolicyPasswordRead(ctx, d, meta)
}

func resourcePolicyPasswordDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if err := ensureNotDefaultPolicy(d); err != nil {
		return diag.FromErr(err)
	}
	if err := deletePolicyV6(ctx, d, meta); err != nil {
		return diag.Errorf("failed to delete password policy: %v", err)
	}
	return nil
}

func buildPasswordPolicy(d *schema.ResourceData) *v6okta.PasswordPolicy {
	template := v6okta.NewPasswordPolicy(d.Get("name").(string), "PASSWORD")
	template.SetStatus(d.Get("status").(string))
	if description, ok := d.GetOk("description"); ok {
		template.SetDescription(description.(string))
	}
	if priority, ok := d.GetOk("priority"); ok {
		template.SetPriority(int32(priority.(int)))
	}
	authProvider := &v6okta.PasswordPolicyAuthenticationProviderCondition{}
	authProvider.SetProvider(d.Get("auth_provider").(string))
	conditions := &v6okta.PasswordPolicyConditions{
		AuthProvider: authProvider,
		People:       getGroupsV6(d),
	}
	template.Conditions = conditions
	passwordSettings := &v6okta.PasswordPolicyPasswordSettings{
		Age: &v6okta.PasswordPolicyPasswordSettingsAge{
			ExpireWarnDays: utils.Int32Ptr(d.Get("password_expire_warn_days").(int)),
			HistoryCount:   utils.Int32Ptr(d.Get("password_history_count").(int)),
			MaxAgeDays:     utils.Int32Ptr(d.Get("password_max_age_days").(int)),
			MinAgeMinutes:  utils.Int32Ptr(d.Get("password_min_age_minutes").(int)),
		},
		Complexity: &v6okta.PasswordPolicyPasswordSettingsComplexity{
			Dictionary: &v6okta.PasswordDictionary{
				Common: &v6okta.PasswordDictionaryCommon{
					Exclude: utils.BoolPtr(d.Get("password_dictionary_lookup").(bool)),
				},
			},
			ExcludeAttributes: getExcludedAttrs(d.Get("password_exclude_first_name").(bool), d.Get("password_exclude_last_name").(bool)),
			ExcludeUsername:   utils.BoolPtr(d.Get("password_exclude_username").(bool)),
			MinLength:         utils.Int32Ptr(d.Get("password_min_length").(int)),
			MinLowerCase:      utils.Int32Ptr(d.Get("password_min_lowercase").(int)),
			MinNumber:         utils.Int32Ptr(d.Get("password_min_number").(int)),
			MinSymbol:         utils.Int32Ptr(d.Get("password_min_symbol").(int)),
			MinUpperCase:      utils.Int32Ptr(d.Get("password_min_uppercase").(int)),
		},
		Lockout: &v6okta.PasswordPolicyPasswordSettingsLockout{
			AutoUnlockMinutes:               utils.Int32Ptr(d.Get("password_auto_unlock_minutes").(int)),
			MaxAttempts:                     utils.Int32Ptr(d.Get("password_max_lockout_attempts").(int)),
			ShowLockoutFailures:             utils.BoolPtr(d.Get("password_show_lockout_failures").(bool)),
			UserLockoutNotificationChannels: utils.ConvertInterfaceToStringSet(d.Get("password_lockout_notification_channels")),
		},
	}
	buildPasswordComplexityExtras(d, passwordSettings.Complexity)
	logoutEnabled := d.Get("breached_password_logout_enabled").(bool)
	delegatedWorkflowId := d.Get("breached_password_delegated_workflow_id").(string)
	if logoutEnabled || delegatedWorkflowId != "" {
		bp := v6okta.NewPasswordPolicyPasswordSettingsBreachedProtection()
		bp.SetExpireAfterDays(*utils.Int32Ptr(d.Get("breached_password_expire_after_days").(int)))
		bp.SetLogoutEnabled(logoutEnabled)
		if delegatedWorkflowId != "" {
			bp.SetDelegatedWorkflowId(delegatedWorkflowId)
		}
		passwordSettings.BreachedProtection = bp
	}
	template.Settings = &v6okta.PasswordPolicySettings{
		Password: passwordSettings,
		Recovery: &v6okta.PasswordPolicyRecoverySettings{
			Factors: &v6okta.PasswordPolicyRecoveryFactors{
				OktaCall: &v6okta.PasswordPolicyRecoveryFactorSettings{
					Status: utils.StringPtr(d.Get("call_recovery").(string)),
				},
				OktaSms: &v6okta.PasswordPolicyRecoveryFactorSettings{
					Status: utils.StringPtr(d.Get("sms_recovery").(string)),
				},
				OktaEmail: &v6okta.PasswordPolicyRecoveryEmail{
					Properties: &v6okta.PasswordPolicyRecoveryEmailProperties{
						RecoveryToken: &v6okta.PasswordPolicyRecoveryEmailRecoveryToken{
							TokenLifetimeMinutes: utils.Int32Ptr(d.Get("recovery_email_token").(int)),
						},
					},
					Status: utils.StringPtr(d.Get("email_recovery").(string)),
				},
				RecoveryQuestion: &v6okta.PasswordPolicyRecoveryQuestion{
					Properties: &v6okta.PasswordPolicyRecoveryQuestionProperties{
						Complexity: &v6okta.PasswordPolicyRecoveryQuestionComplexity{
							MinLength: utils.Int32Ptr(d.Get("question_min_length").(int)),
						},
					},
					Status: utils.StringPtr(d.Get("question_recovery").(string)),
				},
			},
		},
		Delegation: &v6okta.PasswordPolicyDelegationSettings{
			Options: &v6okta.PasswordPolicyDelegationSettingsOptions{
				SkipUnlock: utils.BoolPtr(d.Get("skip_unlock").(bool)),
			},
		},
	}
	return template
}

func getExcludedAttrs(excludeFirstName, excludeLastName bool) []string {
	var excludedAttrs []string
	if excludeFirstName {
		excludedAttrs = append(excludedAttrs, "firstName")
	}
	if excludeLastName {
		excludedAttrs = append(excludedAttrs, "lastName")
	}
	return excludedAttrs
}

// setPasswordExcludedAttrs sets both exclusion flags from the policy's
// excludeAttributes, so a flag reads back as false once the attribute is
// removed in Okta.
func setPasswordExcludedAttrs(d *schema.ResourceData, excludedAttrs []string) {
	_ = d.Set("password_exclude_first_name", slices.Contains(excludedAttrs, "firstName"))
	_ = d.Set("password_exclude_last_name", slices.Contains(excludedAttrs, "lastName"))
}

// maxConsecutiveRepeatingCharactersKey is the API's JSON key for this setting.
// okta-sdk-golang v6 models it as MaxConsecutiveCharacters under the outdated
// key "maxConsecutiveCharacters", so it is sent and read via
// AdditionalProperties instead of the typed field.
const maxConsecutiveRepeatingCharactersKey = "maxConsecutiveRepeatingCharacters"

func buildPasswordComplexityExtras(d *schema.ResourceData, complexity *v6okta.PasswordPolicyPasswordSettingsComplexity) {
	if v, ok := d.GetOk("password_max_consecutive_repeating_characters"); ok {
		if complexity.AdditionalProperties == nil {
			complexity.AdditionalProperties = map[string]interface{}{}
		}
		complexity.AdditionalProperties[maxConsecutiveRepeatingCharactersKey] = int32(v.(int))
	}
	if v, ok := d.GetOk("password_oel_statement"); ok {
		complexity.SetOelStatement(v.(string))
	}
}

func setPasswordComplexityExtras(d *schema.ResourceData, complexity *v6okta.PasswordPolicyPasswordSettingsComplexity) {
	if v, ok := complexity.AdditionalProperties[maxConsecutiveRepeatingCharactersKey].(float64); ok {
		_ = d.Set("password_max_consecutive_repeating_characters", int(v))
	} else {
		_ = d.Set("password_max_consecutive_repeating_characters", nil)
	}
	_ = d.Set("password_oel_statement", complexity.GetOelStatement())
}

package idaas

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	v6okta "github.com/okta/okta-sdk-golang/v6/okta"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/okta/terraform-provider-okta/okta/utils"
)

const defaultEnhancedDynamicZone = "DefaultEnhancedDynamicZone"

func resourceNetworkZone() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceNetworkZoneCreate,
		ReadContext:   resourceNetworkZoneRead,
		UpdateContext: resourceNetworkZoneUpdate,
		DeleteContext: resourceNetworkZoneDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Description: "Creates an Okta Network Zone. This resource allows you to create and configure an Okta Network Zone.",
		DeprecationMessage: "`okta_network_zone` is deprecated and will be removed in a future release. " +
			"Use `okta_zone_ip`, `okta_zone_dynamic` or `okta_zone_dynamic_v2` instead.",
		Schema: map[string]*schema.Schema{
			"dynamic_locations": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "Array of locations ISO-3166-1(2) included. Format code: countryCode OR countryCode-regionCode. Use with type `DYNAMIC` or `DYNAMIC_V2`",
				Elem:        &schema.Schema{Type: schema.TypeString},
				MaxItems:    75,
			},
			"dynamic_locations_exclude": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "Array of locations ISO-3166-1(2) excluded. Format code: countryCode OR countryCode-regionCode. Use with type `DYNAMIC_V2`",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"dynamic_proxy_type": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Type of proxy being controlled by this dynamic network zone - can be one of `Any`, `TorAnonymizer` or `NotTorAnonymizer`. Use with type `DYNAMIC`",
			},
			"gateways": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "Array of values in CIDR/range form depending on the way it's been declared (i.e. CIDR will contain /suffix). Please check API docs for examples. Use with type `IP`",
				Elem: &schema.Schema{
					Type:             schema.TypeString,
					ValidateFunc:     validateIPaddress,
					DiffSuppressFunc: suppressIPDiff,
				},
				Set: hashIPAddress,
			},
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Name of the Network Zone Resource",
			},
			"proxies": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "Array of values in CIDR/range form depending on the way it's been declared (i.e. CIDR will contain /suffix). Please check API docs for examples. Can not be set if `usage` is set to `BLOCKLIST`. Use with type `IP`",
				Elem: &schema.Schema{
					Type:             schema.TypeString,
					ValidateFunc:     validateIPaddress,
					DiffSuppressFunc: suppressIPDiff,
				},
				Set: hashIPAddress,
			},
			"type": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Type of the Network Zone - can be `IP`, `DYNAMIC` or `DYNAMIC_V2` only",
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "ACTIVE",
				Description:  "Network Status - can either be `ACTIVE` or `INACTIVE` only",
				ValidateFunc: validation.StringInSlice([]string{"ACTIVE", "INACTIVE"}, false),
			},
			"usage": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Usage of the Network Zone - can be either `POLICY` or `BLOCKLIST`. By default, it is `POLICY`",
				Default:     "POLICY",
			},
			"asns": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "List of asns included. Format of each array value: a string representation of an ASN numeric value. Use with type `DYNAMIC` or `DYNAMIC_V2`",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"ip_service_categories_include": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "List of ip service included. Use with type `DYNAMIC_V2`",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"ip_service_categories_exclude": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "List of ip service excluded. Use with type `DYNAMIC_V2`",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"set_usage_as_exempt_list": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Set this parameter to true in your request when you update the DefaultExemptIpZone to allow IPs through the blocklist.",
			},
			"system": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "Indicates a system Network Zone",
			},
		},
	}
}

func resourceNetworkZoneCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	err := validateNetworkZone(d)
	if err != nil {
		return diag.FromErr(err)
	}
	payload, err := buildNetworkZone(d)
	if err != nil {
		return diag.FromErr(err)
	}
	if d.Get("name").(string) == "DefaultExemptIpZone" {
		return diag.Errorf("the DefaultExemptIpZone is a built-in Okta network zone and cannot be created. " +
			"Please use 'terraform import okta_network_zone.<resource_name> <zone_id>' to manage it")
	}
	if d.Get("name").(string) == "BlockedIpZone" {
		return diag.Errorf("the BlockedIpZone is a built-in Okta network zone and cannot be created. " +
			"Please use 'terraform import okta_network_zone.<resource_name> <zone_id>' to manage it")
	}
	zone, _, err := getOktaV6ClientFromMetadata(meta).NetworkZoneAPI.CreateNetworkZone(ctx).Zone(payload).Execute()
	if err != nil {
		return diag.Errorf("failed to create network zone: %v", err)
	}
	nzID, err := concreteNetworkZoneID(zone)
	if err != nil {
		return diag.Errorf("failed to create network zone: %v", err)
	}
	d.SetId(nzID)
	if d.Get("status").(string) == "ACTIVE" {
		zone, _, err = getOktaV6ClientFromMetadata(meta).NetworkZoneAPI.ActivateNetworkZone(ctx, d.Id()).Execute()
		if err != nil {
			return diag.Errorf("failed to activate network zone: %v", err)
		}
	} else {
		zone, _, err = getOktaV6ClientFromMetadata(meta).NetworkZoneAPI.DeactivateNetworkZone(ctx, d.Id()).Execute()
		if err != nil {
			return diag.Errorf("failed to deactivate network zone: %v", err)
		}
	}
	err = mapNetworkZoneToState(d, zone)
	if err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceNetworkZoneRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	zone, resp, err := getOktaV6ClientFromMetadata(meta).NetworkZoneAPI.GetNetworkZone(ctx, d.Id()).Execute()
	if err := utils.SuppressErrorOn404_V6(resp, err); err != nil {
		return diag.Errorf("failed to get network zone: %v", err)
	}
	if zone == nil {
		d.SetId("")
		return nil
	}
	err = mapNetworkZoneToState(d, zone)
	if err != nil {
		return diag.Errorf("failed to set network zone properties: %v", err)
	}
	return nil
}

func resourceNetworkZoneUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	err := validateNetworkZone(d)
	if err != nil {
		return diag.FromErr(err)
	}

	err = updateDefaultEnhancedDynamicZone(d, meta)
	if err != nil {
		return diag.Errorf("failed to update network zone: %v", err)
	}

	payload, err := buildNetworkZone(d)
	if err != nil {
		return diag.FromErr(err)
	}
	zone, _, err := getOktaV6ClientFromMetadata(meta).NetworkZoneAPI.ReplaceNetworkZone(ctx, d.Id()).Zone(payload).Execute()
	if err != nil {
		return diag.Errorf("failed to update network zone: %v", err)
	}

	name := d.Get("name").(string)

	if name != "DefaultExemptIpZone" && name != "BlockedIpZone" {
		if d.Get("status").(string) == "ACTIVE" {
			zone, _, err = getOktaV6ClientFromMetadata(meta).NetworkZoneAPI.ActivateNetworkZone(ctx, d.Id()).Execute()
			if err != nil {
				return diag.Errorf("failed to activate network zone: %v", err)
			}
		} else {
			zone, _, err = getOktaV6ClientFromMetadata(meta).NetworkZoneAPI.DeactivateNetworkZone(ctx, d.Id()).Execute()
			if err != nil {
				return diag.Errorf("failed to deactivate network zone: %v", err)
			}
		}
	}
	// Read the zone state from the API
	err = mapNetworkZoneToState(d, zone)
	if err != nil {
		return diag.FromErr(err)
	}
	// The GET API does not return useAsExemptList, so persist it from the config
	return nil
}

func resourceNetworkZoneDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// System zones (e.g. DefaultExemptIpZone, BlockedIpZone) cannot be deleted
	// from Okta, so just remove them from state.
	if d.Get("system").(bool) || d.Get("name").(string) == "DefaultExemptIpZone" {
		return nil
	}
	_, resp, err := getOktaV6ClientFromMetadata(meta).NetworkZoneAPI.DeactivateNetworkZone(ctx, d.Id()).Execute()
	if err := utils.SuppressErrorOn404_V6(resp, err); err != nil {
		return diag.Errorf("failed to deactivate network zone: %v", err)
	}
	resp, err = getOktaV6ClientFromMetadata(meta).NetworkZoneAPI.DeleteNetworkZone(ctx, d.Id()).Execute()
	if err := utils.SuppressErrorOn404_V6(resp, err); err != nil {
		return diag.Errorf("failed to delete network zone: %v", err)
	}
	return nil
}

func buildNetworkZone(d *schema.ResourceData) (v6okta.ListNetworkZones200ResponseInner, error) {
	var resp v6okta.ListNetworkZones200ResponseInner
	zoneType := d.Get("type").(string)
	switch zoneType {
	case "IP":
		ipnz := v6okta.IPNetworkZone{}
		ipnz.SetName(d.Get("name").(string))
		ipnz.SetType(zoneType)
		ipnz.SetUsage(d.Get("usage").(string))
		if d.Get("name").(string) == "BlockedIpZone" {
			ipnz.SetSystem(d.Get("system").(bool))
		}

		if values, ok := d.GetOk("gateways"); ok {
			ipnz.SetGateways(buildAddressObjList(values.(*schema.Set)))
		}
		if values, ok := d.GetOk("proxies"); ok {
			ipnz.SetProxies(buildAddressObjList(values.(*schema.Set)))
		}
		if status, ok := d.GetOk("status"); ok {
			ipnz.SetStatus(status.(string))
		}
		if usageAsExemptList, ok := d.GetOk("set_usage_as_exempt_list"); ok {
			ipnz.SetUseAsExemptList(usageAsExemptList.(bool))
		}
		resp.IPNetworkZone = &ipnz
		return resp, nil
	case "DYNAMIC":
		dynz := v6okta.DynamicNetworkZone{}
		dynz.SetName(d.Get("name").(string))
		dynz.SetType(zoneType)
		dynz.SetUsage(d.Get("usage").(string))
		dynz.SetProxyType(d.Get("dynamic_proxy_type").(string))
		dynz.SetAsns(utils.ConvertInterfaceToStringSetNullable(d.Get("asns")))
		var locationsList []v6okta.NetworkZoneLocation
		if values, ok := d.GetOk("dynamic_locations"); ok {
			locationsList = buildLocationList(values.(*schema.Set))
		}
		dynz.SetLocations(locationsList)
		if status, ok := d.GetOk("status"); ok {
			dynz.SetStatus(status.(string))
		}
		resp.DynamicNetworkZone = &dynz
		return resp, nil
	case "DYNAMIC_V2":
		dyv2nz := v6okta.EnhancedDynamicNetworkZone{}
		dyv2nz.SetName(d.Get("name").(string))
		dyv2nz.SetType(zoneType)
		dyv2nz.SetUsage(d.Get("usage").(string))
		asns := v6okta.EnhancedDynamicNetworkZoneAllOfAsns{Include: utils.ConvertInterfaceToStringSetNullable(d.Get("asns"))}
		dyv2nz.SetAsns(asns)
		var locationsListInclude []v6okta.NetworkZoneLocation
		if values, ok := d.GetOk("dynamic_locations"); ok {
			locationsListInclude = buildLocationList(values.(*schema.Set))
		}
		var locationsListExclude []v6okta.NetworkZoneLocation
		if values, ok := d.GetOk("dynamic_locations_exclude"); ok {
			locationsListExclude = buildLocationList(values.(*schema.Set))
		}
		locations := v6okta.EnhancedDynamicNetworkZoneAllOfLocations{Include: locationsListInclude, Exclude: locationsListExclude}
		dyv2nz.SetLocations(locations)

		ipService := v6okta.EnhancedDynamicNetworkZoneAllOfIpServiceCategories{Include: utils.ConvertInterfaceToStringSetNullable(d.Get("ip_service_categories_include")), Exclude: utils.ConvertInterfaceToStringSetNullable(d.Get("ip_service_categories_exclude"))}
		dyv2nz.SetIpServiceCategories(ipService)
		if status, ok := d.GetOk("status"); ok {
			dyv2nz.SetStatus(status.(string))
		}
		resp.EnhancedDynamicNetworkZone = &dyv2nz
		return resp, nil
	default:
		return resp, fmt.Errorf("unknown network zone type %v", zoneType)
	}
}

func buildAddressObjList(values *schema.Set) []v6okta.NetworkZoneAddress {
	var addressObjList []v6okta.NetworkZoneAddress
	for _, value := range values.List() {
		addr := value.(string)
		obj := v6okta.NetworkZoneAddress{}
		// Let API handle the type - if it contains "/" it's CIDR, otherwise RANGE
		if strings.Contains(addr, "/") {
			obj.SetType("CIDR")
		} else {
			obj.SetType("RANGE")
		}
		obj.SetValue(addr)
		addressObjList = append(addressObjList, obj)
	}
	return addressObjList
}

func buildLocationList(values *schema.Set) []v6okta.NetworkZoneLocation {
	var locationsList []v6okta.NetworkZoneLocation
	for _, value := range values.List() {
		if strings.Contains(value.(string), "-") {
			obj := v6okta.NetworkZoneLocation{}
			obj.SetCountry(strings.Split(value.(string), "-")[0])
			obj.SetRegion(value.(string))
			locationsList = append(locationsList, obj)
		} else {
			obj := v6okta.NetworkZoneLocation{}
			obj.SetCountry(value.(string))
			locationsList = append(locationsList, obj)
		}
	}
	return locationsList
}

func flattenAddresses(gateways []v6okta.NetworkZoneAddress) interface{} {
	if len(gateways) == 0 {
		return nil
	}
	arr := make([]interface{}, len(gateways))
	for i := range gateways {
		arr[i] = canonicalIPAddress(gateways[i].GetValue())
	}
	return schema.NewSet(hashIPAddress, arr)
}

func flattenDynamicLocations(locations []v6okta.NetworkZoneLocation) interface{} {
	if len(locations) == 0 {
		return nil
	}
	arr := make([]interface{}, len(locations))
	for i := range locations {
		if strings.Contains(locations[i].GetRegion(), "-") {
			arr[i] = locations[i].GetRegion()
		} else {
			arr[i] = locations[i].GetCountry()
		}
	}
	return schema.NewSet(schema.HashString, arr)
}

func validateNetworkZone(d *schema.ResourceData) error {
	proxies, ok := d.GetOk("proxies")
	if d.Get("usage").(string) != "POLICY" && ok && proxies.(*schema.Set).Len() != 0 {
		return fmt.Errorf(`zones with usage = "BLOCKLIST" cannot have trusted proxies`)
	}
	return nil
}

func updateDefaultEnhancedDynamicZone(d *schema.ResourceData, meta interface{}) error {
	status, ok := d.GetOk("status")
	if d.Get("name").(string) == defaultEnhancedDynamicZone && ok {
		switch status.(string) {
		case "ACTIVE":
			_, _, err := getOktaV5ClientFromMetadata(meta).NetworkZoneAPI.ActivateNetworkZone(context.Background(), d.Id()).Execute()
			return err
		case "INACTIVE":
			_, _, err := getOktaV5ClientFromMetadata(meta).NetworkZoneAPI.DeactivateNetworkZone(context.Background(), d.Id()).Execute()
			return err
		}
	}
	return nil
}

func concreteNetworkZoneID(src *v6okta.ListNetworkZones200ResponseInner) (id string, err error) {
	if src == nil {
		return "", errors.New("list network zone response is nil")
	}
	nz := src.GetActualInstance()
	if nz == nil {
		return "", errors.New("okta list network zone response does not contain a concrete type")
	}
	switch v := nz.(type) {
	case *v6okta.DynamicNetworkZone:
		id = v.GetId()
	case *v6okta.EnhancedDynamicNetworkZone:
		id = v.GetId()
	case *v6okta.IPNetworkZone:
		id = v.GetId()
	}
	if id == "" {
		err = fmt.Errorf("list network zone response does not contain a concrete type %T", src)
	}
	return
}

func mapNetworkZoneToState(d *schema.ResourceData, data *v6okta.ListNetworkZones200ResponseInner) error {
	if data == nil {
		return errors.New("list network zone response is nil")
	}
	nz := data.GetActualInstance()
	if nz == nil {
		return errors.New("okta list network zone response does not contain a concrete type")
	}
	var err error
	switch v := nz.(type) {
	case *v6okta.DynamicNetworkZone:
		_ = d.Set("name", v.GetName())
		_ = d.Set("type", v.GetType())
		_ = d.Set("status", v.GetStatus())
		_ = d.Set("usage", v.GetUsage())
		_ = d.Set("dynamic_proxy_type", v.GetProxyType())
		_ = d.Set("asns", utils.ConvertStringSliceToSetNullable(v.GetAsns()))
		err = utils.SetNonPrimitives(d, map[string]interface{}{
			"dynamic_locations": flattenDynamicLocations(v.GetLocations()),
		})
	case *v6okta.EnhancedDynamicNetworkZone:
		_ = d.Set("name", v.GetName())
		_ = d.Set("type", v.GetType())
		_ = d.Set("status", v.GetStatus())
		_ = d.Set("usage", v.GetUsage())
		if asns, ok := v.GetAsnsOk(); ok {
			err = utils.SetNonPrimitives(d, map[string]interface{}{
				"asns": utils.ConvertStringSliceToSetNullable(asns.GetInclude()),
			})
		}
		if location, ok := v.GetLocationsOk(); ok {
			err = utils.SetNonPrimitives(d, map[string]interface{}{
				"dynamic_locations":         flattenDynamicLocations(location.GetInclude()),
				"dynamic_locations_exclude": flattenDynamicLocations(location.GetExclude()),
			})
		}
		if ips, ok := v.GetIpServiceCategoriesOk(); ok {
			err = utils.SetNonPrimitives(d, map[string]interface{}{
				"ip_service_categories_include": utils.ConvertStringSliceToSetNullable(ips.GetInclude()),
				"ip_service_categories_exclude": utils.ConvertStringSliceToSetNullable(ips.GetExclude()),
			})
		}
	case *v6okta.IPNetworkZone:
		_ = d.Set("name", v.GetName())
		_ = d.Set("type", v.GetType())
		_ = d.Set("status", v.GetStatus())
		_ = d.Set("usage", v.GetUsage())
		_ = d.Set("system", v.GetSystem())
		err = utils.SetNonPrimitives(d, map[string]interface{}{
			"gateways": flattenAddresses(v.GetGateways()),
			"proxies":  flattenAddresses(v.GetProxies()),
		})
	}
	return err
}

func validateIPaddress(v interface{}, k string) (warnings []string, errors []error) {
	addr := v.(string)
	if strings.Contains(addr, "/") {
		if _, _, err := net.ParseCIDR(addr); err != nil {
			errors = append(errors, fmt.Errorf("invalid CIDR format: %v", addr))
		}
	} else if strings.Contains(addr, "-") {
		parts := strings.Split(addr, "-")
		if len(parts) != 2 || net.ParseIP(parts[0]) == nil || net.ParseIP(parts[1]) == nil {
			errors = append(errors, fmt.Errorf("invalid IP range format: %v", addr))
		}
	} else if net.ParseIP(addr) == nil {
		errors = append(errors, fmt.Errorf("invalid IP address format: %v", addr))
	}
	return
}

func suppressIPDiff(k, old, new string, d *schema.ResourceData) bool {
	return canonicalIPAddress(old) == canonicalIPAddress(new)
}

// canonicalIPAddress collapses a range whose start and end are the same IP
// ("1.2.3.4-1.2.3.4") to the bare IP ("1.2.3.4"). Other values are returned
// unchanged.
func canonicalIPAddress(addr string) string {
	if parts := strings.Split(addr, "-"); len(parts) == 2 && parts[0] == parts[1] {
		return parts[0]
	}
	return addr
}

// hashIPAddress is the set hash for gateways and proxies. Set elements are
// matched by hash, so a single IP must hash the same whether it is written as
// "1.2.3.4" or "1.2.3.4-1.2.3.4". Otherwise Terraform sees a removal plus an
// addition and the plan never converges.
func hashIPAddress(v interface{}) int {
	return schema.HashString(canonicalIPAddress(v.(string)))
}

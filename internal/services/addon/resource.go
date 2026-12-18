// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package addon

import (
	"github.com/dodopayments/terraform-provider-dodopayments/internal/engine"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// NewResource returns the dodopayments_addon resource.
func NewResource() resource.Resource {
	return engine.NewResource(resourceSpec)()
}

var resourceSpec = &engine.ResourceSpec{
	Name:             "addon",
	IDProperty:       "id",
	ParentParams:     []string{},
	CreateMethod:     "POST",
	CreatePath:       "addons",
	CreatePathParam:  "",
	ReadPath:         "addons/%s",
	UpdatePath:       "addons/%s",
	UpdateMethod:     "PATCH",
	DeletePath:       "addons/%s",
	DeleteMethod:     "DELETE",
	CreateFields:     []string{"currency", "description", "max_quantity", "min_quantity", "name", "price", "price_tiers", "pricing_model", "tax_category", "trial_billing"},
	UpdateFields:     []string{"currency", "description", "image_id", "max_quantity", "min_quantity", "name", "price", "price_tiers", "pricing_model", "tax_category", "trial_billing"},
	UpdateOnlyFields: []string{"image_id"},
	UpdateFull:       false,
	Rules: engine.Rules{
		JSONAttrs:   map[string]bool{},
		KeepPrior:   map[string]bool{"image_id": true},
		ListKeys:    map[string]string{},
		StripPrefix: map[string]string{},
		Aliases:     map[string]string{},
		Decimals:    map[string]bool{},
	},
	WriteOnly:        []string{},
	MergeMaps:        map[string]bool{},
	ReadAfterWrite:   false,
	ArchivedProperty: "",
	DestroyWarning:   "",
	ReplaceFields:    []string{},
	IdentitySchema: identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"id": identityschema.StringAttribute{
				Description:       "The ID of the addon.",
				RequiredForImport: true,
			},
		},
	},
	Schema: schema.Schema{
		Version:             0,
		MarkdownDescription: "Manages a addon.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "id of the Addon.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"business_id": schema.StringAttribute{
				MarkdownDescription: "Unique identifier for the business to which the addon belongs.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "Created time.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"currency": schema.StringAttribute{
				MarkdownDescription: "The currency of the Addon.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.OneOf("AED", "ALL", "AMD", "ANG", "AOA", "ARS", "AUD", "AWG", "AZN", "BAM", "BBD", "BDT", "BGN", "BHD", "BIF", "BMD", "BND", "BOB", "BRL", "BSD", "BWP", "BYN", "BZD", "CAD", "CHF", "CLP", "CNY", "COP", "CRC", "CUP", "CVE", "CZK", "DJF", "DKK", "DOP", "DZD", "EGP", "ETB", "EUR", "FJD", "FKP", "GBP", "GEL", "GHS", "GIP", "GMD", "GNF", "GTQ", "GYD", "HKD", "HNL", "HRK", "HTG", "HUF", "IDR", "ILS", "INR", "IQD", "JMD", "JOD", "JPY", "KES", "KGS", "KHR", "KMF", "KRW", "KWD", "KYD", "KZT", "LAK", "LBP", "LKR", "LRD", "LSL", "LYD", "MAD", "MDL", "MGA", "MKD", "MMK", "MNT", "MOP", "MRU", "MUR", "MVR", "MWK", "MXN", "MYR", "MZN", "NAD", "NGN", "NIO", "NOK", "NPR", "NZD", "OMR", "PAB", "PEN", "PGK", "PHP", "PKR", "PLN", "PYG", "QAR", "RON", "RSD", "RUB", "RWF", "SAR", "SBD", "SCR", "SEK", "SGD", "SHP", "SLE", "SLL", "SOS", "SRD", "SSP", "STN", "SVC", "SZL", "THB", "TND", "TOP", "TRY", "TTD", "TWD", "TZS", "UAH", "UGX", "USD", "UYU", "UZS", "VES", "VND", "VUV", "WST", "XAF", "XCD", "XOF", "XPF", "YER", "ZAR", "ZMW")},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description of the Addon. If you remove this attribute from the configuration, the API keeps the last value.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"image": schema.StringAttribute{
				MarkdownDescription: "Image of the Addon.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"image_id": schema.StringAttribute{
				MarkdownDescription: "Addon image id after its uploaded to S3.\nPass `null` to remove the existing image, omit to keep it unchanged.",
				Optional:            true,
			},
			"max_quantity": schema.Int64Attribute{
				MarkdownDescription: "The maximum quantity of the addon for each unit of the product. It must be equal to or\nmore than `min_quantity`, and 1 or more. Omit it for no limit.",
				Optional:            true,
			},
			"min_quantity": schema.Int64Attribute{
				MarkdownDescription: "The minimum quantity of the addon for each unit of the product. A value of 1 or more\nmakes the addon required. The default is 0. If you remove this attribute from the configuration, the API keeps the last value.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the Addon.",
				Required:            true,
			},
			"price": schema.Int64Attribute{
				MarkdownDescription: "The unit price of a flat addon. It is necessary for the flat pricing model. For the volume\nand graduated pricing models, the server stores the first tier price. If you remove this attribute from the configuration, the API keeps the last value.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown(), priceFromTiers{}},
			},
			"price_tiers": schema.ListNestedAttribute{
				MarkdownDescription: "The tiers of a volume or a graduated addon: 2 to 20 tiers. The first tier starts\nat 1. Each next tier starts at the max of the previous tier plus 1. Only the last\ntier has a null max. A volume tier needs a unit_price of 1 or more. A graduated\ntier can have a unit_price of 0, but not all tiers.",
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"max": schema.Int64Attribute{
							MarkdownDescription: "The last quantity of the tier. Only the last tier has null, and it must have null. If you remove this attribute from the configuration, the API keeps the last value.",
							Optional:            true,
							Computed:            true,
						},
						"min": schema.Int64Attribute{
							MarkdownDescription: "The first quantity of the tier. The first tier starts at 1.",
							Required:            true,
						},
						"unit_price": schema.Int64Attribute{
							MarkdownDescription: "The price of one unit in this tier, in the lowest unit of the add-on currency. It must\nbe 0 or more.",
							Required:            true,
						},
					},
				},
			},
			"pricing_model": schema.StringAttribute{
				MarkdownDescription: "The pricing model of the addon. The default is `flat`. If you remove this attribute from the configuration, the API keeps the last value.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators:          []validator.String{stringvalidator.OneOf("flat", "volume", "graduated")},
			},
			"tax_category": schema.StringAttribute{
				MarkdownDescription: "Tax category applied to this Addon.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.OneOf("digital_products", "saas", "e_book", "edtech", "live_tutoring")},
			},
			"trial_billing": schema.StringAttribute{
				MarkdownDescription: "When the addon bills in a trial of its subscription. `at_trial_end` (the default) bills it\nwith the plan at the trial end. `upfront` charges it at signup and at each change in the\ntrial, for the time until the trial end. If you remove this attribute from the configuration, the API keeps the last value.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators:          []validator.String{stringvalidator.OneOf("at_trial_end", "upfront")},
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "Updated time.",
				Computed:            true,
			},
		},
	},
}

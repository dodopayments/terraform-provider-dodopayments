package addon

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// priceFromTiers marks a price that the configuration omits as unknown when the
// apply changes the pricing model or the tiers. For a volume or graduated addon the
// server stores the first tier price, so the prior state value would not match the
// value that the apply returns ("Provider produced inconsistent result after apply").
//
// It compares the configuration, not the plan, with the prior state: the plan of
// pricing_model is not final yet when this modifier runs. An omitted pricing_model
// keeps the last value on the server, thus it is not a change.
type priceFromTiers struct{}

type priceTier struct {
	Max       types.Int64 `tfsdk:"max"`
	Min       types.Int64 `tfsdk:"min"`
	UnitPrice types.Int64 `tfsdk:"unit_price"`
}

func (priceFromTiers) Description(context.Context) string {
	return "The value is unknown when pricing_model or price_tiers changes and the configuration omits the price."
}

func (m priceFromTiers) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (priceFromTiers) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	if !req.ConfigValue.IsNull() || req.State.Raw.IsNull() {
		return
	}

	var cfgModel, priorModel types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("pricing_model"), &cfgModel)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("pricing_model"), &priorModel)...)
	var cfgList, priorList types.List
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("price_tiers"), &cfgList)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("price_tiers"), &priorList)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if (!cfgModel.IsNull() && !cfgModel.Equal(priorModel)) || cfgList.IsUnknown() {
		resp.PlanValue = types.Int64Unknown()
		return
	}

	var cfgTiers, priorTiers []priceTier
	resp.Diagnostics.Append(cfgList.ElementsAs(ctx, &cfgTiers, false)...)
	resp.Diagnostics.Append(priorList.ElementsAs(ctx, &priorTiers, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if tiersChanged(cfgTiers, priorTiers) {
		resp.PlanValue = types.Int64Unknown()
	}
}

// tiersChanged reports whether the configured tiers differ from the prior tiers. A max
// that the configuration omits keeps its prior value, thus it is not compared.
func tiersChanged(cfg, prior []priceTier) bool {
	if len(cfg) != len(prior) {
		return true
	}
	for i := range cfg {
		if !cfg[i].Min.Equal(prior[i].Min) || !cfg[i].UnitPrice.Equal(prior[i].UnitPrice) {
			return true
		}
		if !cfg[i].Max.IsNull() && !cfg[i].Max.Equal(prior[i].Max) {
			return true
		}
	}
	return false
}

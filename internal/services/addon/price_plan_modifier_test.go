package addon

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type tier struct{ min, max, unitPrice any }

// addonValue builds an addon object of the resource schema. Attributes that `attrs`
// omits are null.
func addonValue(t *testing.T, attrs map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	objType := resourceSpec.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	vals := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		if v, ok := attrs[name]; ok {
			vals[name] = v
		} else {
			vals[name] = tftypes.NewValue(typ, nil)
		}
	}
	return tftypes.NewValue(objType, vals)
}

func tiersValue(t *testing.T, tiers ...tier) tftypes.Value {
	t.Helper()
	objType := resourceSpec.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	listType := objType.AttributeTypes["price_tiers"].(tftypes.List)
	elemType := listType.ElementType.(tftypes.Object)
	elems := make([]tftypes.Value, 0, len(tiers))
	for _, tr := range tiers {
		elems = append(elems, tftypes.NewValue(elemType, map[string]tftypes.Value{
			"min":        tftypes.NewValue(tftypes.Number, tr.min),
			"max":        tftypes.NewValue(tftypes.Number, tr.max),
			"unit_price": tftypes.NewValue(tftypes.Number, tr.unitPrice),
		}))
	}
	return tftypes.NewValue(listType, elems)
}

func str(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }

func runPriceModifier(t *testing.T, config, state map[string]tftypes.Value) types.Int64 {
	t.Helper()
	ctx := context.Background()
	sch := resourceSpec.Schema
	req := planmodifier.Int64Request{
		Config:      tfsdk.Config{Schema: sch, Raw: addonValue(t, config)},
		State:       tfsdk.State{Schema: sch, Raw: addonValue(t, state)},
		Plan:        tfsdk.Plan{Schema: sch, Raw: addonValue(t, config)},
		ConfigValue: types.Int64Null(),
		StateValue:  types.Int64Value(100),
		PlanValue:   types.Int64Value(100),
	}
	if v, ok := config["price"]; ok && !v.IsNull() {
		req.ConfigValue = types.Int64Value(100)
	}
	resp := &planmodifier.Int64Response{PlanValue: req.PlanValue}
	priceFromTiers{}.PlanModifyInt64(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("diagnostics: %v", resp.Diagnostics)
	}
	return resp.PlanValue
}

func TestPriceFromTiers(t *testing.T) {
	volume := func(price int) map[string]tftypes.Value {
		return map[string]tftypes.Value{
			"pricing_model": str("volume"),
			"price_tiers":   tiersValue(t, tier{1, 10, price}, tier{11, nil, 50}),
		}
	}
	priorVolume := map[string]tftypes.Value{
		"pricing_model": str("volume"),
		"price_tiers":   tiersValue(t, tier{1, 10, 100}, tier{11, nil, 50}),
	}

	cases := map[string]struct {
		config, state map[string]tftypes.Value
		wantUnknown   bool
	}{
		"tiers unchanged keeps the prior price": {volume(100), priorVolume, false},
		"tier price changes":                    {volume(200), priorVolume, true},
		"pricing model changes": {
			map[string]tftypes.Value{"pricing_model": str("graduated"), "price_tiers": priorVolume["price_tiers"]},
			priorVolume, true,
		},
		"omitted pricing model is not a change": {
			map[string]tftypes.Value{"price_tiers": priorVolume["price_tiers"]},
			priorVolume, false,
		},
		"omitted max keeps its prior value": {
			map[string]tftypes.Value{"pricing_model": str("volume"), "price_tiers": tiersValue(t, tier{1, nil, 100}, tier{11, nil, 50})},
			map[string]tftypes.Value{"pricing_model": str("volume"), "price_tiers": tiersValue(t, tier{1, 10, 100}, tier{11, nil, 50})},
			false,
		},
		"tiers removed": {
			map[string]tftypes.Value{"pricing_model": str("flat")},
			priorVolume, true,
		},
		"unknown tiers": {
			map[string]tftypes.Value{"price_tiers": tftypes.NewValue(priorVolume["price_tiers"].Type(), tftypes.UnknownValue)},
			priorVolume, true,
		},
		"configured price is left alone": {
			map[string]tftypes.Value{"price": tftypes.NewValue(tftypes.Number, 100), "pricing_model": str("graduated")},
			priorVolume, false,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := runPriceModifier(t, tc.config, tc.state)
			if got.IsUnknown() != tc.wantUnknown {
				t.Fatalf("unknown = %v, want %v (plan %s)", got.IsUnknown(), tc.wantUnknown, got)
			}
		})
	}
}

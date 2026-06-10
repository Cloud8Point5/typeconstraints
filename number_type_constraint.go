package typeconstraints

import (
	"math"
	"slices"

	"github.com/Cloud8Point5/cloud_control_plugin_lib/datastructures"
)

type NumberTypeConstraint struct {
	Minimum *float64  `codec:"minimum"`
	Maximum *float64  `codec:"maximum"`
	Step    *float64  `codec:"step"`
	Options []float64 `codec:"options"`
}

func (ntc NumberTypeConstraint) Validate(value interface{}) bool {

	if value == nil {
		return true
	}

	numValue, ok := value.(float64)
	if !ok {
		return false
	}

	if ntc.Minimum != nil && numValue < *ntc.Minimum {
		return false
	}

	if ntc.Maximum != nil && numValue > *ntc.Maximum {
		return false
	}

	if ntc.Step != nil && math.Mod(numValue, *ntc.Step) != 0 {
		return false
	}

	if ntc.Options != nil {
		if !slices.Contains(ntc.Options, numValue) {
			return false
		}
	}

	return true

}
func (ntc NumberTypeConstraint) Serialize() SerializableTypeConstraint {
	return SerializableTypeConstraint{
		Type: TypeNumber,
		Props: map[string]any{
			"minimum": ntc.Minimum,
			"maximum": ntc.Maximum,
			"step":    ntc.Step,
			"options": ntc.Options,
		},
	}
}
func (ntc NumberTypeConstraint) Apply(input any) (bool, any) {

	valid := ntc.Validate(input)
	if !valid {
		return false, nil
	}

	if input == nil {
		return true, nil
	}
	return true, input.(float64)

}
func (ntc NumberTypeConstraint) IsSupersetOf(other TypeConstraint) bool {

	otherCasted, ok := other.(NumberTypeConstraint)
	if !ok {
		return false
	}

	if otherCasted.Minimum != nil {
		if ntc.Minimum == nil || *ntc.Minimum < *otherCasted.Minimum {
			return false
		}
	}
	if otherCasted.Maximum != nil {
		if ntc.Maximum == nil || *ntc.Maximum > *otherCasted.Maximum {
			return false
		}
	}
	if otherCasted.Step != nil {
		if ntc.Step == nil || math.Mod(*ntc.Step, *otherCasted.Step) != 0 {
			return false
		}
	}

	// from options must be a subset of to options
	if otherCasted.Options != nil {
		if ntc.Options == nil {
			return false
		}
		for _, option := range ntc.Options {
			if !slices.Contains(otherCasted.Options, option) {
				return false
			}
		}
	}
	return true

}
func deserializeNumberConstraint(serialized SerializableTypeConstraint) NumberTypeConstraint {
	return NumberTypeConstraint{
		Minimum: datastructures.MapGetPointer[float64](serialized.Props, "minimum"),
		Maximum: datastructures.MapGetPointer[float64](serialized.Props, "maximum"),
		Step:    datastructures.MapGetPointer[float64](serialized.Props, "step"),
		Options: datastructures.MapGet[[]float64](serialized.Props, "options"),
	}
}

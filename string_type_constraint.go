package typeconstraints

import (
	"regexp"
	"slices"

	"github.com/Cloud8Point5/cloud_control_plugin_lib/datastructures"
)

type StringTypeConstraint struct {
	MaxLength *int           `codec:"minLength"`
	MinLength *int           `codec:"maxLength"`
	Pattern   *regexp.Regexp `codec:"pattern"`
	Options   []string       `codec:"options"`
}

func (stc StringTypeConstraint) Validate(value interface{}) bool {

	if value == nil {
		return true
	}

	strValue, ok := value.(string)
	if !ok {
		return false
	}

	length := len(strValue)

	if stc.MinLength != nil && length < *stc.MinLength {
		return false
	}
	if stc.MaxLength != nil && length > *stc.MaxLength {
		return false
	}

	if stc.Pattern != nil && !stc.Pattern.MatchString(strValue) {
		return false
	}

	if stc.Options != nil {
		if !slices.Contains(stc.Options, strValue) {
			return false
		}
	}

	return true

}
func (stc StringTypeConstraint) Serialize() SerializableTypeConstraint {
	var regexProp any
	if stc.Pattern == nil {
		regexProp = nil
	} else {
		regexProp = stc.Pattern.String()
	}
	return SerializableTypeConstraint{
		Type: TypeString,
		Props: map[string]any{
			"maxLength": stc.MaxLength,
			"minLength": stc.MinLength,
			"pattern":   regexProp,
			"options":   stc.Options,
		},
	}
}
func (stc StringTypeConstraint) Apply(input any) (bool, any) {

	valid := stc.Validate(input)
	if !valid {
		return false, nil
	}

	if input == nil {
		return true, nil
	}
	return true, input.(string)

}
func (stc StringTypeConstraint) IsSupersetOf(other TypeConstraint) bool {

	otherCasted, ok := other.(StringTypeConstraint)
	if !ok {
		return false
	}

	if otherCasted.MinLength != nil {
		if stc.MinLength == nil || *stc.MinLength < *otherCasted.MinLength {
			return false
		}
	}
	if otherCasted.MaxLength != nil {
		if stc.MaxLength == nil || *stc.MaxLength > *otherCasted.MaxLength {
			return false
		}
	}
	if otherCasted.Pattern != nil {
		// if to uses a regex, from must use the same regex
		if stc.Pattern == nil || (*otherCasted.Pattern).String() != (*stc.Pattern).String() {
			return false
		}
	}

	// from options must be a subset of to options
	if otherCasted.Options != nil {
		if stc.Options == nil {
			return false
		}
		for _, option := range stc.Options {
			if !slices.Contains(otherCasted.Options, option) {
				return false
			}
		}
	}

	return true

}
func deserializeStringConstraint(serialized SerializableTypeConstraint) StringTypeConstraint {
	patternString := datastructures.MapGetPointer[string](serialized.Props, "pattern")
	var pattern *regexp.Regexp
	if patternString == nil {
		pattern = nil
	} else {
		exp, err := regexp.Compile(*patternString)
		if err != nil {
			pattern = nil
		} else {
			pattern = exp
		}
	}
	return StringTypeConstraint{
		MaxLength: datastructures.MapGetPointer[int](serialized.Props, "maxLength"),
		MinLength: datastructures.MapGetPointer[int](serialized.Props, "minLength"),
		Pattern:   pattern,
		Options:   datastructures.MapGet[[]string](serialized.Props, "options"),
	}
}

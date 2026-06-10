package typeconstraints

import "github.com/Cloud8Point5/cloud_control_plugin_lib/datastructures"

type SliceTypeConstraint struct {
	MinLength       *int           `codec:"minLength"`
	MaxLength       *int           `codec:"maxLength"`
	ValueConstraint TypeConstraint `codec:"valueConstraint"`
}

func (stc SliceTypeConstraint) Validate(value interface{}) bool {

	if value == nil {
		return true
	}

	sliceValue, ok := value.([]any)
	if !ok {
		return false
	}

	length := len(sliceValue)

	if stc.MinLength != nil && length < *stc.MinLength {
		return false
	}
	if stc.MaxLength != nil && length > *stc.MaxLength {
		return false
	}

	if stc.ValueConstraint != nil {
		for _, value := range sliceValue {
			if !stc.ValueConstraint.Validate(value) {
				return false
			}
		}
	}

	return true

}
func (stc SliceTypeConstraint) Apply(input any) (bool, any) {

	valid := stc.Validate(input)
	if !valid {
		return false, nil
	}

	if input == nil {
		return true, nil
	}
	return true, input.([]any)
}
func (stc SliceTypeConstraint) Serialize() SerializableTypeConstraint {
	var valueVal SerializableTypeConstraint
	if stc.ValueConstraint == nil {
		valueVal = serializedAnyConstraint
	} else {
		valueVal = stc.ValueConstraint.Serialize()
	}
	return SerializableTypeConstraint{
		Type: TypeSlice,
		Props: map[string]any{
			"minLength": stc.MinLength,
			"maxLength": stc.MaxLength,
		},
		SubConstraints: map[string]SerializableTypeConstraint{
			"valueConstraint": valueVal,
		},
	}
}
func (stc SliceTypeConstraint) IsSupersetOf(other TypeConstraint) bool {

	otherCasted, ok := other.(SliceTypeConstraint)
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

	if stc.ValueConstraint != nil && !stc.ValueConstraint.IsSupersetOf(otherCasted) {
		return false
	}

	return true

}
func deserializeSliceConstraint(serialized SerializableTypeConstraint) SliceTypeConstraint {
	svc, exists := serialized.SubConstraints["valueConstraint"]
	if !exists {
		svc = serializedAnyConstraint
	}
	valConstraint := DeserializeTypeConstraint(svc)
	return SliceTypeConstraint{
		MinLength:       datastructures.MapGetPointer[int](serialized.Props, "minLength"),
		MaxLength:       datastructures.MapGetPointer[int](serialized.Props, "maxLength"),
		ValueConstraint: valConstraint,
	}
}

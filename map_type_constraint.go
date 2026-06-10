package typeconstraints

import (

	"fmt"

	"github.com/Cloud8Point5/cloud_control_plugin_lib/datastructures"
)

type MapTypeConstraintDataType = map[string]any
type MapTypeConstraint struct {
	MinEntries      *int                      `codec:"minEntries"`
	MaxEntries      *int                      `codec:"maxEntries"`
	Strict          bool                      `codec:"strict"` // default false; makes it disallow extra properties. By default, extra properties that are not specified in the type constraint are allowed.
	Entries         map[string]TypeConstraint `codec:"entries"`
	KeyConstraint   TypeConstraint            `codec:"keyConstraint"`
	ValueConstraint TypeConstraint            `codec:"valueConstraint"`
}

func (mtc MapTypeConstraint) Validate(value interface{}) bool {

	if value == nil {
		return true
	}
	mapValue, ok := value.(map[string]any)
	if !ok {
		mvAny, ok := value.(map[any]any)
		if !ok {
			return false
		}
		mapValue = datastructures.StringKeys(mvAny)
	}

	length := len(mapValue)

	if mtc.MinEntries != nil && length < *mtc.MinEntries {
		return false
	}
	if mtc.MaxEntries != nil && length > *mtc.MaxEntries {
		return false
	}

	// validate predetermined fields for struct-like maps
	undefinedKeys := make([]string, 0)
	if mtc.Entries != nil {
		for key, constraint := range mtc.Entries {
			value := mapValue[key]
			if constraint != nil {
				if !constraint.Validate(value) {
					return false
				}
			}
		}
		if mtc.Strict {
			for key := range mapValue {
				_, exists := mtc.Entries[key]
				if !exists {
					return false
				}
			}
		} else {
			for key := range mapValue {
				_, exists := mtc.Entries[key]
				if !exists {
					undefinedKeys = append(undefinedKeys, key)
				}
			}
		}
	} else {
		for key := range mapValue {
			undefinedKeys = append(undefinedKeys, key)
		}
	}

	// validate extra fields or all fields for non-struct-like maps
	if mtc.KeyConstraint != nil {
		for _, key := range undefinedKeys {
			if !mtc.KeyConstraint.Validate(key) {
				return false
			}
		}
	}
	if mtc.ValueConstraint != nil {
		for _, key := range undefinedKeys {
			value := mapValue[key]
			if !mtc.ValueConstraint.Validate(value) {
				return false
			}
		}
	}

	return true

}
func (mtc MapTypeConstraint) Apply(input any) (bool, any) {

	valid := mtc.Validate(input)
	if !valid {
		return false, nil
	}

	if input == nil {
		return true, nil
	}

	mapValue, ok := input.(map[string]any)
	if !ok {
		mvAny, ok := input.(map[any]any)
		if !ok {
			return false, nil
		}
		mapValue = datastructures.StringKeys(mvAny)
	}
	return true, mapValue

}
func (mtc MapTypeConstraint) Serialize() SerializableTypeConstraint {
	var keyCon SerializableTypeConstraint
	if mtc.KeyConstraint == nil {
		keyCon = serializedAnyConstraint
	} else {
		keyCon = mtc.KeyConstraint.Serialize()
	}
	var valCon SerializableTypeConstraint
	if mtc.KeyConstraint == nil {
		valCon = serializedAnyConstraint
	} else {
		valCon = mtc.ValueConstraint.Serialize()
	}
	var entriesCon = make(map[string]SerializableTypeConstraint)
	if mtc.Entries != nil {
		for k, v := range mtc.Entries {
			entriesCon[k] = v.Serialize()
		}
	}

	out := SerializableTypeConstraint{
		Type: TypeMap,
		Props: map[string]any{
			"minEntries": mtc.MinEntries,
			"maxEntries": mtc.MaxEntries,
			"strict":     mtc.Strict,
		},
		SubConstraints: map[string]SerializableTypeConstraint{
			"keyConstraint":   keyCon,
			"valueConstraint": valCon,
		},
	}

	for k, v := range entriesCon {
		out.SubConstraints[k] = v
	}

	return out

}
func (mtc MapTypeConstraint) IsSupersetOf(other TypeConstraint) bool {

	otherCasted, ok := other.(MapTypeConstraint)
	if !ok {
		return false
	}

	if otherCasted.MinEntries != nil {
		if mtc.MinEntries == nil || *mtc.MinEntries < *otherCasted.MinEntries {
			return false
		}
	}
	if otherCasted.MaxEntries != nil {
		if mtc.MaxEntries == nil || *mtc.MaxEntries > *otherCasted.MaxEntries {
			return false
		}
	}
	if mtc.KeyConstraint != nil && !mtc.KeyConstraint.IsSupersetOf(otherCasted.KeyConstraint) {
		return false
	}
	if mtc.ValueConstraint != nil && !mtc.ValueConstraint.IsSupersetOf(otherCasted.ValueConstraint) {
		return false
	}

	if mtc.Entries != nil {
		if otherCasted.Entries == nil {
			return false
		}

		if mtc.Strict {
			if !otherCasted.Strict {
				return false
			}

			// make sure other has no extra properties
			for key, _ := range otherCasted.Entries {
				_, exists := mtc.Entries[key]
				if !exists {
					return false
				}
			}
		}

		// make sure all of the required properties exist and that they are compatible
		for key, fromConstraint := range mtc.Entries {
			otherConstraint, exists := otherCasted.Entries[key]
			if !exists {
				return false
			}

			if fromConstraint != nil {
				if otherConstraint == nil {
					fmt.Println("J")
					return false
				}

				if !fromConstraint.IsSupersetOf(otherConstraint) {
					fmt.Println("K")
					return false
				}
			}

		}

	}

	return true

}
func deserializeMapConstraint(serialized SerializableTypeConstraint) MapTypeConstraint {

	skc, exists := serialized.SubConstraints["keyConstraint"]
	if !exists {
		skc = serializedAnyConstraint
	}
	keyConstraint := DeserializeTypeConstraint(skc)

	svc, exists := serialized.SubConstraints["valueConstraint"]
	if !exists {
		svc = serializedAnyConstraint
	}
	valConstraint := DeserializeTypeConstraint(svc)

	entries := make(map[string]TypeConstraint)
	for k, stc := range serialized.SubConstraints {
		if k == "keyConstraint" || k == "valueConstraint" {
			continue
		}
		// fmt.Println(k, "\n     ", stc, "\n\n     ", DeserializeTypeConstraint(stc))
		entries[k] = DeserializeTypeConstraint(stc)
	}

	return MapTypeConstraint{
		MinEntries:      datastructures.MapGetPointer[int](serialized.Props, "minEntries"),
		MaxEntries:      datastructures.MapGetPointer[int](serialized.Props, "maxEntries"),
		Strict:          datastructures.MapGet[bool](serialized.Props, "strict"),
		ValueConstraint: valConstraint,
		KeyConstraint:   keyConstraint,
		Entries:         entries,
	}
}

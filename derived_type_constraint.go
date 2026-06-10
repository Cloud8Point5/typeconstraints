package typeconstraints

import (
	"fmt"

	"github.com/Cloud8Point5/cloud_control_plugin_lib/datastructures"
)

// DerivedTypeConstraint is a special type constraint that allows the conversion of a value satisfying its BaseConstraint (the abstract type)
// into a more complex concrete type. For example, it may convert a map with predefined entries into a concrete struct.
type DerivedTypeConstraint[AbstractType any, ConcreteType any] struct {
	BaseConstraint TypeConstraint
	Converter func(input AbstractType) (ConcreteType, error)
}

func (dtc DerivedTypeConstraint[_, _]) Validate(value any) bool {
	return dtc.BaseConstraint.Validate(value)
}
func (dtc DerivedTypeConstraint[_, _]) Serialize() SerializableTypeConstraint {
	return dtc.BaseConstraint.Serialize()
}
func (dtc DerivedTypeConstraint[_, _]) IsSupersetOf(other TypeConstraint) bool {
	return dtc.BaseConstraint.IsSupersetOf(other)
}
func (dtc DerivedTypeConstraint[AbstractType, ConcreteType]) Apply(input any) (bool, any) {
	
	valid, applied := dtc.BaseConstraint.Apply(input)
	if !valid {
		return false, nil
	}
	if input == nil {
		return true, nil
	}

	converted, err := dtc.ConvertToConcrete(applied)
	if err != nil {
		fmt.Println("concrete conversion error", err)
		return false, nil
	}
	return true, converted
}
func (dtc DerivedTypeConstraint[AbstractType, ConcreteType]) ConvertToConcrete(input any) (ConcreteType, error) {

	casted, ok := input.(AbstractType)
	if !ok {
		return datastructures.Zero[ConcreteType](), fmt.Errorf("input not of correct type (%T)", casted)
	}

	converted, err := dtc.Converter(casted)
	if err != nil {
		return datastructures.Zero[ConcreteType](), fmt.Errorf("error converting to %T: %w", converted, err)
	}

	return converted, nil
}
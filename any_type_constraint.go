package typeconstraints

type AnyTypeConstraint struct {}

func (_ AnyTypeConstraint) Validate(value interface{}) bool {
	return true
}
func (_ AnyTypeConstraint) Serialize() SerializableTypeConstraint {
	return SerializableTypeConstraint{
		Type: TypeAny,
		Props: map[string]any{},
	}
}
func (_ AnyTypeConstraint) IsSupersetOf(other TypeConstraint) bool {
	return true
}
func (_ AnyTypeConstraint) Apply(input any) (bool, any) {
	return true, input
}
func deserializeAnyConstraint(_ SerializableTypeConstraint) AnyTypeConstraint {
	return AnyTypeConstraint{}
}


var serializedAnyConstraint = AnyTypeConstraint{}.Serialize()
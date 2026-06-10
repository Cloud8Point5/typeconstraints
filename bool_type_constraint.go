package typeconstraints

type BooleanTypeConstraint struct {}

func (btc BooleanTypeConstraint) Validate(value interface{}) bool {

	if value == nil {
		return true
	}

	_, ok := value.(bool)
	return ok

}
func (btc BooleanTypeConstraint) Serialize() SerializableTypeConstraint {
	return SerializableTypeConstraint{
		Type: TypeBool,
		Props: map[string]any{},
	}
}
func (btc BooleanTypeConstraint) Apply(input any) (bool, any) {
	valid := btc.Validate(input)
	if !valid {return false, nil}

	if input == nil {return true, nil}
	return true, input.(bool)
}
func (btc BooleanTypeConstraint) IsSupersetOf(other TypeConstraint) bool {

	_, ok := other.(BooleanTypeConstraint)
	return ok

}
func deserializeBoolConstraint(serialized SerializableTypeConstraint) BooleanTypeConstraint {
	return BooleanTypeConstraint{}
}
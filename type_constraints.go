package typeconstraints

type TypeType int
const (
	TypeAny TypeType = iota
	TypeBool
	TypeNumber
	TypeString
	TypeSlice
	TypeMap
	TypeUnion
)

type SerializableTypeConstraint struct {
	Type  TypeType       `codec:"type" mapstructure:"type"`
	Props map[string]any `codec:"props" mapstructure:"props"`
	SubConstraints map[string]SerializableTypeConstraint `codec:"subConstraints" mapstructure:"subConstraints"`
}

type TypeConstraint interface {
	// Validate checkes that its input conforms to the constraint.
	Validate(any) bool
	Serialize() SerializableTypeConstraint

	// IsSupersetOf checks if a value fitting in otherConstraint will also fit into this constraint.
	IsSupersetOf(otherConstraint TypeConstraint) bool
	
	// Apply validates its input and converts it into the type specified by the constraint.
	Apply(any) (valid bool, converted any)
}

func DeserializeTypeConstraint(input SerializableTypeConstraint) TypeConstraint {
	switch input.Type {
	case TypeAny:
		return deserializeAnyConstraint(input)
	case TypeBool:
		return deserializeBoolConstraint(input)
	case TypeNumber:
		return deserializeNumberConstraint(input)
	case TypeString:
		return deserializeStringConstraint(input)
	case TypeSlice:
		return deserializeSliceConstraint(input)
	case TypeMap:
		return deserializeMapConstraint(input)
	case TypeUnion:
		return deserializeUnionConstraint(input)
	}
	return nil // should never get here
}

func CombineTypeConstraints(A TypeConstraint, B TypeConstraint) TypeConstraint {
	if A.IsSupersetOf(B) {
		return A
	} else if B.IsSupersetOf(A) {
		return B
	} else if aAsUnion, ok := A.(UnionTypeConstraint); ok {
		if bAsUnion, ok := B.(UnionTypeConstraint); ok {
			for _, member := range bAsUnion.Members {
				// not a great way to duplicate the constraint, but it works for now.
				aAsUnion.Members = append(aAsUnion.Members, DeserializeTypeConstraint(member.Serialize()))
			}
			return aAsUnion
		} else {	
			aAsUnion.Members = append(aAsUnion.Members, DeserializeTypeConstraint(B.Serialize()))
			return aAsUnion
		}
	} else if bAsUnion, ok := B.(UnionTypeConstraint); ok {
		bAsUnion.Members = append(bAsUnion.Members, DeserializeTypeConstraint(A.Serialize()))
		return bAsUnion
	} else {		
		return UnionTypeConstraint{
			Members: []TypeConstraint{A, B},
		}
	}
}

package typeconstraints

import (
	"fmt"
	"strconv"
)

type UnionTypeConstraint struct {
	Members []TypeConstraint
}

func (utc UnionTypeConstraint) Validate(value interface{}) bool {

	for _, member := range utc.Members {
		if member.Validate(value) {return true}
	}
	return false

}
func (utc UnionTypeConstraint) Serialize() SerializableTypeConstraint {
	subConstraints := make(map[string]SerializableTypeConstraint)
	for i, member := range utc.Members {
		subConstraints[fmt.Sprint(i)] = member.Serialize()
	}
	return SerializableTypeConstraint{
		Type: TypeString,
		Props: map[string]any{},
		SubConstraints: subConstraints,
	}
}
func (utc UnionTypeConstraint) Apply(input any) (bool, any) {

	for _, member := range utc.Members {
		valid, applied := member.Apply(input)
		if valid {
			return true, applied
		}
	}
	return false, nil
	
}
func (utc UnionTypeConstraint) IsSupersetOf(other TypeConstraint) bool {
	
	switch other := other.(type) {
	case UnionTypeConstraint:
		// each member of the other union must be compatible with a member of this union
		otherMembers:
		for _, otherMember := range other.Members {
			for _, member := range utc.Members {
				if member.IsSupersetOf(otherMember) {
					continue otherMembers
				}
			}
			return false
		}
		return true
	default:
		for _, member := range utc.Members {
			if member.IsSupersetOf(other) {
				return true
			}
		}
		return false
	}

}
func deserializeUnionConstraint(serialized SerializableTypeConstraint) UnionTypeConstraint {
	
	members := make([]TypeConstraint, len(serialized.SubConstraints))

	for key, sMember := range serialized.SubConstraints {
		idx, err := strconv.Atoi(key)
		if err != nil || idx < 0 || idx >= len(members) {
			continue
		}
		members[idx] = DeserializeTypeConstraint(sMember)
	}

	return UnionTypeConstraint{
		Members: members,
	}
}
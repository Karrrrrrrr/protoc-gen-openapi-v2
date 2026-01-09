package generator

import (
	v3 "github.com/google/gnostic/openapiv3"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func (g *OpenAPIv3Reflector) enumKindSchema(field protoreflect.FieldDescriptor) *v3.SchemaOrReference {
	g.enumMap[string(field.Enum().FullName())] = field
	s := &v3.SchemaOrReference{
		Oneof: &v3.SchemaOrReference_Reference{
			Reference: &v3.Reference{
				XRef: "#/components/schemas/" + string(field.Enum().FullName()),
			},
		},
	}

	return s
}

func (g *OpenAPIv3Reflector) enumsToV3Any(field protoreflect.FieldDescriptor, enumValues ...int32) []*v3.Any {
	stringList := g.enumToStringSlice(field, enumValues...)
	list := []*v3.Any{}
	for _, v := range stringList {
		n := &v3.Any{
			Yaml: string(v),
		}
		list = append(list, n)
	}
	return list
}

func (g *OpenAPIv3Reflector) enumToStringSlice(field protoreflect.FieldDescriptor, enumValues ...int32) []string {
	list := []string{}
	values := field.Enum().Values()
	for i := 0; i < values.Len(); i++ {
		if len(enumValues) == 0 || has(enumValues, int32(values.Get(i).Index())) {
			v := values.Get(i)
			// skip default unspecified values
			list = append(list, string(v.Name()))
		}
	}

	return list
}

// enumValues returns of list of enum ids for a given field
func (g *OpenAPIv3Reflector) enumValues(field protoreflect.FieldDescriptor) []int32 {
	values := field.Enum().Values()
	var list []int32
	for i := 0; i < values.Len(); i++ {
		list = append(list, int32(values.Get(i).Index()))
	}
	return list
}

func remove(list []int32, idxs ...int32) []int32 {
	var filtered []int32
	for _, v := range idxs {
		if !has(list, v) {
			filtered = append(filtered, int32(v))
		}
	}
	return filtered
}

func has(list []int32, idx int32) bool {
	for _, v := range list {
		if v == idx {
			return true
		}
	}
	return false
}

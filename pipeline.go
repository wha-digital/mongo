package mongo

import (
	"github.com/globalsign/mgo/bson"
	"reflect"
	"sync"
)

func Lookup(collection, localfield, foreignField, as string) bson.M {
	return bson.M{
		"$lookup": bson.M{
			"from":         collection,
			"localField":   localfield,
			"foreignField": foreignField,
			"as":           as,
		},
	}
}

func MatchPipeline(args sync.Map) []bson.M {
	pipelines := []bson.M{}
	var match = bson.M{}
	if v, ok := args.Load("query"); ok {
		if v != nil {
			switch reflect.TypeOf(v).String() {
			case "map[string]interface {}":
				match = bson.M{
					"$match": v.(map[string]interface{}),
				}
			case "bson.M":
				match = bson.M{
					"$match": v.(bson.M),
				}
			}
		} else {
			match = bson.M{
				"$match": v.(bson.M),
			}
		}
	}
	AddPipeline(&pipelines, match)
	return pipelines

}

func SelectPipeline(args sync.Map) []bson.M {
	pipelines := []bson.M{}
	var selectField = bson.M{}
	if v, ok := args.Load("select"); ok {
		if v != nil {
			switch reflect.TypeOf(v).String() {
			case "map[string]interface{}":
				selectField = bson.M{
					"$project": v.(map[string]interface{}),
				}
			case "bson.M":
				selectField = bson.M{
					"$project": v.((bson.M)),
				}
			}
		} else {
			selectField = bson.M{
				"$project": v.((bson.M)),
			}
		}
	}
	AddPipeline(&pipelines, selectField)
	return pipelines

}

func MappingPipeline(args map[string]interface{}, anothoerPipe ...bson.M) []bson.M {
	pipelines := []bson.M{}
	var match = bson.M{}
	var selectField = bson.M{}
	if v, ok := args["query"]; ok {
		if v != nil {
			switch reflect.TypeOf(v).String() {
			case "map[string]interface {}":
				match = bson.M{
					"$match": v.(map[string]interface{}),
				}
			case "bson.M":
				match = bson.M{
					"$match": v.(bson.M),
				}
			}
		} else {
			match = bson.M{
				"$match": v.(bson.M),
			}
		}
	}

	if v, ok := args["select"]; ok {
		if v != nil {
			switch reflect.TypeOf(v).String() {
			case "map[string]interface{}":
				selectField = bson.M{
					"$project": v.(map[string]interface{}),
				}
			case "bson.M":
				selectField = bson.M{
					"$project": v.((bson.M)),
				}
			}
		} else {
			selectField = bson.M{
				"$project": v.((bson.M)),
			}
		}
	}

	AddPipeline(&pipelines, match, selectField)

	if anothoerPipe != nil {
		if len(anothoerPipe) > 0 {
			for _, pipe := range anothoerPipe {
				AddPipeline(&pipelines, pipe)
			}
		}
	}

	return pipelines
}

func AddPipeline(pipelines *[]bson.M, anothoerPipe ...bson.M) {
	if anothoerPipe != nil {
		if len(anothoerPipe) > 0 {
			for _, pipe := range anothoerPipe {
				if notempty := isPipeEmpty(pipe); notempty {
					*pipelines = append((*pipelines), pipe)
				}
			}
		}
	}
}

func isPipeEmpty(pipe bson.M) bool {
	if pipe == nil {
		return false
	}
	if len(pipe) > 0 {
		return true
	}
	return false
}


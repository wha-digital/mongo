package mongo

import (
	"reflect"
	"time"

	"github.com/gofrs/uuid"
	helperModel "gitlab.whabitofficial.com/backend/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CastBsonToMapString(bm primitive.M) map[string]interface{} {
	if len(bm) > 0 {
		var m = make(map[string]interface{})

		fillMap(bm, &m)
		return m
	}

	return nil
}

func fillMap(src primitive.M, dest *map[string]interface{}) {
	for key, value := range src {
		if value == nil {
			(*dest)[key] = nil
			continue
		}
		vtype := reflect.ValueOf(value)

		switch vtype.Type().Kind() {
		case reflect.Array:
			if !vtype.IsZero() {
				/* primitive.ObjectID */
				switch vtype.Type() {
				case reflect.TypeOf(primitive.ObjectID{}):
					(*dest)[key] = []byte(vtype.Interface().(primitive.ObjectID).Hex())
				default:
					(*dest)[key] = vtype.Interface()
				}
			}
		case reflect.Slice:
			/* primitive.A */
			if !vtype.IsNil() {
				if vtype.IsZero() || vtype.Len() == 0 {
					(*dest)[key] = []interface{}{}
					continue
				}
				var nestVals = vtype.Interface().(primitive.A)
				var nestedSlice = make([]interface{}, len(nestVals))

				for index, _ := range nestVals {
					if nestVals[index] == nil {
						continue
					}
					nestValType := reflect.ValueOf(nestVals[index])
					switch nestValType.Type() {
					case reflect.TypeOf(primitive.M{}):
						m := make(map[string]interface{})
						fillMap(nestVals[index].(primitive.M), &m)
						nestedSlice[index] = m
					case reflect.TypeOf(map[string]interface{}{}):
						m := make(map[string]interface{})
						fillMap(primitive.M(nestVals[index].(map[string]interface{})), &m)
						nestedSlice[index] = m
					case reflect.TypeOf(primitive.Binary{}):
						nestedSlice[index] = uuid.FromBytesOrNil(nestVals[index].(primitive.Binary).Data)
					default:
						nestedSlice[index] = nestVals[index]
					}
				}

				(*dest)[key] = nestedSlice
			}
		case reflect.Struct:
			if !vtype.IsZero() {
				/* may be primitive.Binary */
				switch vtype.Type() {
				case reflect.TypeOf(primitive.Binary{}):
					(*dest)[key] = uuid.FromBytesOrNil(vtype.Interface().(primitive.Binary).Data)
				default:
					(*dest)[key] = vtype.Interface()
				}
			}
		case reflect.String:
			(*dest)[key] = vtype.String()
		case reflect.Int:
			(*dest)[key] = int(vtype.Int())
		case reflect.Int8:
			(*dest)[key] = int8(vtype.Int())
		case reflect.Int16:
			(*dest)[key] = int16(vtype.Int())
		case reflect.Int32:
			(*dest)[key] = int32(vtype.Int())
		case reflect.Int64:
			switch vtype.Type() {
			case reflect.TypeOf(primitive.DateTime(0)):
				ti := time.Unix(vtype.Int()/1000, 0)
				(*dest)[key] = helperModel.NewTimestampFromTime(ti).String()
			default:
				(*dest)[key] = vtype.Int()
			}
		case reflect.Bool:
			(*dest)[key] = vtype.Bool()
		case reflect.Float32:
			(*dest)[key] = vtype.Float()
		case reflect.Float64:
			(*dest)[key] = vtype.Float()
		case reflect.Map:
			if !vtype.IsZero() {
				var embbed = make(map[string]interface{})
				fillMap(vtype.Interface().(primitive.M), &embbed)

				(*dest)[key] = embbed
			}
		}
	}
}

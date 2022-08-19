package driver

import (
	"reflect"

	helperModel "git.innovasive.co.th/backend/models"
	frsUUID "github.com/gofrs/uuid"
	googleUUID "github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/bsoncodec"
	"go.mongodb.org/mongo-driver/bson/bsonrw"
)

func DateEncodeValue(ec bsoncodec.EncodeContext, vw bsonrw.ValueWriter, val reflect.Value) error {
	if !val.IsValid() || val.Type() != reflect.TypeOf(helperModel.Date{}) {
		return bsoncodec.ValueEncoderError{Name: "DateTimeEncodeValue", Types: []reflect.Type{reflect.TypeOf(helperModel.Date{})}, Received: val}
	}
	dataTi := val.Interface().(helperModel.Date)

	return vw.WriteString(dataTi.String())
}

func TimestampEncodeValue(ec bsoncodec.EncodeContext, vw bsonrw.ValueWriter, val reflect.Value) error {
	if !val.IsValid() || val.Type() != reflect.TypeOf(helperModel.Timestamp{}) {
		return bsoncodec.ValueEncoderError{Name: "DateTimeEncodeValue", Types: []reflect.Type{reflect.TypeOf(helperModel.Timestamp{})}, Received: val}
	}
	dataTi := val.Interface().(helperModel.Timestamp)

	return vw.WriteString(dataTi.String())
}

func GoogleUUIDEncodeValue(ec bsoncodec.EncodeContext, vw bsonrw.ValueWriter, val reflect.Value) error {
	if !val.IsValid() || val.Type() != reflect.TypeOf(googleUUID.UUID{}) {
		return bsoncodec.ValueEncoderError{Name: "GoogleUUIDEncodeValue", Types: []reflect.Type{reflect.TypeOf(googleUUID.UUID{})}, Received: val}
	}
	b := val.Interface().(googleUUID.UUID)
	return vw.WriteBinaryWithSubtype(b[:], uuidSubtype)
}

func FrsUUIDEncodeValue(ec bsoncodec.EncodeContext, vw bsonrw.ValueWriter, val reflect.Value) error {
	if !val.IsValid() || val.Type() != reflect.TypeOf(frsUUID.UUID{}) {
		return bsoncodec.ValueEncoderError{Name: "uuidEncodeValue", Types: []reflect.Type{reflect.TypeOf(frsUUID.UUID{})}, Received: val}
	}

	b := val.Interface().(frsUUID.UUID)
	return vw.WriteBinaryWithSubtype(b.Bytes(), uuidSubtype)
}

package mongo

import (
	"reflect"

	helperModel "git.innovasive.co.th/backend/models"
	"git.innovasive.co.th/backend/mongo/driver"
	frsUUID "github.com/gofrs/uuid"
	googleUUID "github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsoncodec"
)

/*
	สำหรับ package mongodb-driver
	วิธีใช้ คือ
	mongo.Connect(ctx, options.Client().ApplyURI(uri).SetRetryReads(true).SetRetryWrites(true).SetRegistry(builder.Build()))
*/
func Registry() *bsoncodec.RegistryBuilder {
	var primitiveCodecs bson.PrimitiveCodecs
	builder := bson.NewRegistryBuilder()
	bsoncodec.DefaultValueEncoders{}.RegisterDefaultEncoders(builder)
	bsoncodec.DefaultValueDecoders{}.RegisterDefaultDecoders(builder)

	/* models */
	date := helperModel.Date{}
	timestamp := helperModel.Timestamp{}
	googleUUID := googleUUID.UUID{}
	frsUUID := frsUUID.UUID{}

	/* encoding */
	builder.RegisterTypeEncoder(reflect.TypeOf(date), bsoncodec.ValueEncoderFunc(driver.DateEncodeValue))
	builder.RegisterTypeEncoder(reflect.TypeOf(timestamp), bsoncodec.ValueEncoderFunc(driver.TimestampEncodeValue))
	builder.RegisterTypeEncoder(reflect.TypeOf(googleUUID), bsoncodec.ValueEncoderFunc(driver.GoogleUUIDEncodeValue))
	builder.RegisterTypeEncoder(reflect.TypeOf(frsUUID), bsoncodec.ValueEncoderFunc(driver.FrsUUIDEncodeValue))

	/* decoding */
	builder.RegisterTypeDecoder(reflect.TypeOf(date), bsoncodec.ValueDecoderFunc(driver.DateDecodeValue))
	builder.RegisterTypeDecoder(reflect.TypeOf(timestamp), bsoncodec.ValueDecoderFunc(driver.TimestampDecodeValue))
	builder.RegisterTypeDecoder(reflect.TypeOf(googleUUID), bsoncodec.ValueDecoderFunc(driver.GoogleUUIDDecodeValue))
	builder.RegisterTypeDecoder(reflect.TypeOf(frsUUID), bsoncodec.ValueDecoderFunc(driver.FrsUUIDDecodeValue))

	primitiveCodecs.RegisterPrimitiveCodecs(builder)

	return builder
}

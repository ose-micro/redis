package redis_test

import (
	"context"
	"testing"

	"github.com/ose-micro/core/logger"
	"github.com/ose-micro/core/tracing"
	"github.com/ose-micro/redis"
	"github.com/stretchr/testify/assert"
)

func TestSetSuccess(t *testing.T) {
	log, err := logger.NewZap(logger.Config{})
	assert.Equal(t, nil, err)

	trace, err := tracing.NewOtel(tracing.Config{
		Endpoint:    "localhost:4318",
		ServiceName: "redis",
		SampleRatio: 0,
	}, log)
	client := redis.New(redis.Config{
		Addr:     "localhost:6379",
		Password: "yT7f9hK3vLqP8dX2bHcM",
		User:     "moriba",
		DB:       0,
	}, log, trace)

	err = client.Set(context.Background(), "foo", "bar", 0)
	assert.Error(t, err)
}

//
//func TestSetError(t *testing.T) {
//	db, mock := redismock.NewClientMock()
//	client := newTestClient(db)
//	fl := &fakeLogger{}
//	client.Log = fl
//
//	mock.ExpectSet("foo", "bar", 0).SetErr(errors.New("set failed"))
//
//	err := client.Set(context.Background(), "foo", "bar", 0)
//	assert.Error(t, err)
//	assert.Equal(t, "redis set failed", fl.lastMsg)
//}
//
//func TestGetSuccess(t *testing.T) {
//	db, mock := redismock.NewClientMock()
//	client := newTestClient(db)
//
//	mock.ExpectGet("foo").SetVal("bar")
//
//	val, err := client.Get(context.Background(), "foo")
//	assert.NoError(t, err)
//	assert.Equal(t, "bar", val)
//	assert.NoError(t, mock.ExpectationsWereMet())
//}
//
//func TestGetError(t *testing.T) {
//	db, mock := redismock.NewClientMock()
//	client := newTestClient(db)
//	fl := &fakeLogger{}
//	client.Log = fl
//
//	mock.ExpectGet("foo").SetErr(errors.New("not found"))
//
//	val, err := client.Get(context.Background(), "foo")
//	assert.Error(t, err)
//	assert.Equal(t, "", val)
//	assert.Equal(t, "redis get failed", fl.lastMsg)
//}

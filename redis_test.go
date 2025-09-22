package redis_test

import (
	"context"
	"testing"
)

// fake logger
type fakeLogger struct {
	lastMsg string
}

func (l *fakeLogger) Error(msg string, args ...interface{}) {
	l.lastMsg = msg
}

// fake tracer/span
type fakeTracer struct{}

type fakeSpan struct{}

func (f *fakeTracer) Start(ctx context.Context, name string, opts ...interface{}) (context.Context, *fakeSpan) {
	return ctx, &fakeSpan{}
}
func (s *fakeSpan) End()                  {}
func (s *fakeSpan) RecordError(err error) {}

func TestSetSuccess(t *testing.T) {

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

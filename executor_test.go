package async_test

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/maratori/async"
)

func TestExecutorInvalidMethods(t *testing.T) {
	t.Parallel()
	check := func(name string, method any, reason string) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			handler, err := async.NewExecutor().Register("job", NewDomainService(), method)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "invalid method: "+reason)
			assert.Nil(t, handler)
		})
	}

	check("not a function", "method", "func expected")
	check("no receiver", func() {}, "is not a method")
	check("wrong receiver", (*DomainService).Ptr__String__Nothing, "wrong receiver")
	check("variadic", func(DomainService, ...string) {}, "variadic methods not supported")
	check("non-error result", func(DomainService) bool { return false }, "if method returns something")
	check(
		"two results",
		func(DomainService) (error, bool) { return nil, false },
		"method should return at most 1 value",
	)
	check("nonempty struct", func(DomainService, DomainService) {}, "args[0]: unsupported type")
	check("channel", func(DomainService, chan int) {}, "args[0]: unsupported type chan int")
	check("slice after context and argument", func(DomainService, context.Context, string, []int) {},
		"args[1]: unsupported type []int")
}

func TestExecutorDuplicateRegistrations(t *testing.T) {
	t.Parallel()
	executor := async.NewExecutor()
	service := NewDomainService()
	method := DomainService.Struct__String__Nothing
	handler, err := executor.Register("original", service, method)
	require.NoError(t, err)

	_, err = executor.Register("other", service, method)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "method already registered")
	_, err = executor.Register("original", service, DomainService.Struct__Nothing__Nothing)
	require.EqualError(t, err, `jobName already registered "original"`)

	// A rejected registration must leave the original job usable.
	name, data, err := executor.Prepare(method, "hello")
	require.NoError(t, err)
	assert.Equal(t, "original", name)
	require.NoError(t, handler(context.Background(), data))
	requireSingleElemInChan(t, "hello", service.ch)
}

func TestExecutorInvalidArguments(t *testing.T) {
	t.Parallel()
	executor := async.NewExecutor()
	method := DomainService.Struct__Context_String__Nothing
	_, _, err := executor.Prepare("method")
	require.EqualError(t, err, "func expected, received string")
	_, _, err = executor.Prepare(method, "hello")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not registered method")

	_, err = executor.Register("job", NewDomainService(), method)
	require.NoError(t, err)
	_, _, err = executor.Prepare(method)
	require.EqualError(t, err, "expected 1 args, received 0")
	_, _, err = executor.Prepare(method, "hello", "world")
	require.EqualError(t, err, "expected 1 args, received 2")

	// NaN has the right Go type but cannot be encoded as JSON.
	withFloat := func(DomainService, float64) {}
	_, err = executor.Register("float", NewDomainService(), withFloat)
	require.NoError(t, err)
	_, _, err = executor.Prepare(withFloat, math.NaN())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "can't marshal arguments")
}

func TestExecutorInvalidPayloads(t *testing.T) {
	t.Parallel()
	service := NewDomainService()
	handler, err := async.NewExecutor().Register("job", service, DomainService.Struct__MyEmptyStruct_String__Nothing)
	require.NoError(t, err)
	ctx := context.Background()

	err = handler(ctx, []byte(`{"arg0":`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "can't unmarshal arguments")
	err = handler(ctx, []byte(`{"arg0":{},"type0":"empty struct"}`))
	require.EqualError(t, err, "args[1]: missing value (type string)")
	err = handler(ctx, []byte(`{"arg0":{},"type0":"empty struct","arg1":"abc","type1":"int"}`))
	require.EqualError(t, err, "args[1]: wrong type: string expected, received int")
	requireChanIsEmpty(t, service.ch)
}

func TestExecutorTimeAndDecimal(t *testing.T) {
	t.Parallel()
	executor := async.NewExecutor()
	when := time.Date(2024, time.February, 29, 12, 34, 56, 789, time.UTC)
	amount := decimal.New(12345, -2)
	var gotTime time.Time
	var gotAmount decimal.Decimal
	method := func(_ DomainService, timestamp time.Time, value decimal.Decimal) {
		gotTime, gotAmount = timestamp, value
	}
	handler, err := executor.Register("job", NewDomainService(), method)
	require.NoError(t, err)
	_, data, err := executor.Prepare(method, when, amount)
	require.NoError(t, err)
	require.NoError(t, handler(context.Background(), data))
	assert.Equal(t, when, gotTime)
	assert.True(t, amount.Equal(gotAmount))
}

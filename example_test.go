package async_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/maratori/async"
)

type inbox struct {
	messages []string
}

func (i *inbox) Deliver(ctx context.Context, message string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	i.messages = append(i.messages, message)
	return nil
}

func Example() {
	box := &inbox{}
	executor := async.NewExecutor()
	handler, err := executor.Register("deliver", box, (*inbox).Deliver)
	if err != nil {
		panic(err)
	}

	// The producer queues the name and payload together.
	name, payload, err := executor.Prepare((*inbox).Deliver, "Your report is ready")
	if err != nil {
		panic(err)
	}
	fmt.Println(name)

	// The worker looks up the handler by name and supplies its own context.
	if err := handler(context.Background(), payload); err != nil {
		panic(err)
	}
	fmt.Println(box.messages[0])

	// Output:
	// deliver
	// Your report is ready
}

func ExampleExecutor_Register() {
	box := &inbox{}
	executor := async.NewExecutor()
	handler, err := executor.Register("deliver", box, (*inbox).Deliver)
	if err != nil {
		panic(err)
	}
	_, payload, err := executor.Prepare((*inbox).Deliver, "Your report is ready")
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = handler(ctx, payload)
	fmt.Println(errors.Is(err, context.Canceled))
	fmt.Println(len(box.messages))

	// Output:
	// true
	// 0
}

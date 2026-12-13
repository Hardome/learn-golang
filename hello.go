package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func main() {
	root := context.Background()
	showPropagation(root)
	showResult(root)
	showCancellation(root)
	showTimeout(root)
	showDeadline(root)
	showValues(root)
	showCause(root)
}

func showResult(ctx context.Context) {
	results := make(chan string, 1)
	results <- "готово"
	value, err := waitResult(ctx, results)
	fmt.Println(value, err) // готово <nil>
}

func waitResult(ctx context.Context, results <-chan string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case result, ok := <-results:
		if !ok {
			return "", errors.New("канал закрыт без результата")
		}
		return result, nil
	}
}

func showCancellation(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	results := make(chan string)
	finished := make(chan error, 1)
	go func() {
		_, err := waitResult(ctx, results)
		finished <- err
	}()

	cancel()
	fmt.Println(<-finished) // context canceled
}

func showTimeout(parent context.Context) {
	ctx, cancel := context.WithTimeout(parent, 20*time.Millisecond)
	defer cancel()

	results := make(chan string)
	_, err := waitResult(ctx, results)
	fmt.Println(err)                                      // context deadline exceeded
	fmt.Println(errors.Is(err, context.DeadlineExceeded)) // true
}

func showPropagation(root context.Context) {
	parent, cancelParent := context.WithCancel(root)
	defer cancelParent()

	first, cancelFirst := context.WithCancel(parent)
	defer cancelFirst()
	second, cancelSecond := context.WithCancel(parent)
	defer cancelSecond()

	cancelFirst()
	<-first.Done()
	fmt.Println(first.Err(), parent.Err(), second.Err()) // context canceled <nil> <nil>

	cancelParent()
	<-second.Done()
	fmt.Println(parent.Err(), second.Err()) // context canceled context canceled
}

func showDeadline(parent context.Context) {
	deadline := time.Now().Add(-time.Second)
	ctx, cancel := context.WithDeadline(parent, deadline)
	defer cancel()

	actual, ok := ctx.Deadline()
	fmt.Println(ok, actual.Equal(deadline)) // true true
	fmt.Println(ctx.Err())                  // context deadline exceeded
}

type contextKey string

const requestIDKey contextKey = "requestID"

func withRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func requestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string)
	return id, ok
}

func showValues(root context.Context) {
	ctx := withRequestID(root, "req-42")
	id, ok := requestID(root)
	fmt.Printf("%q %t\n", id, ok) // "" false
	fmt.Println(requestID(ctx))   // req-42 true

	parent, cancel := context.WithCancel(ctx)
	defer cancel()
	detached := context.WithoutCancel(parent)

	cancel()
	<-parent.Done()
	fmt.Println(detached.Err(), detached.Done() == nil) // <nil> true
	fmt.Println(requestID(detached))                    // req-42 true
}

func showCause(parent context.Context) {
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)

	cancel(errors.New("результат больше не нужен"))
	<-ctx.Done()
	fmt.Println(ctx.Err())          // context canceled
	fmt.Println(context.Cause(ctx)) // результат больше не нужен
}

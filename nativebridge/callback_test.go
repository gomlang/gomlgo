package nativebridge

import (
	"reflect"
	"testing"
	"time"
)

func TestCallbackQueueConcurrentBindings(t *testing.T) {
	const workers = 256
	completions := NewInvocationQueue(1)
	defer InvocationQueueClose(completions)
	notifications, ok := invocationQueueValue(completions)
	if !ok {
		t.Fatal("missing completion queue")
	}
	queue := NewCallbackQueueWithCompletion(completions, 2)
	defer CallbackQueueClose(queue)
	if ValidValue(CallbackQueueBindingToken(queue, -1)) || CallbackRequestBinding(nil) != -1 {
		t.Fatal("invalid binding accepted")
	}
	results := make(chan bool, workers)
	for index := range workers {
		value := CallbackQueueBindingToken(queue, index)
		token := value.(reflect.Value).Interface().(*CallbackToken)
		go func() {
			result := token.dispatch(CallbackInvocation{Target: token.Target(), Arguments: Values(index)})
			results <- result.Err == nil && len(result.Values) == 1 && result.Values[0].Int() == int64(index+1)
		}()
	}
	deadline := time.After(5 * time.Second)
	seen := make([]bool, workers)
	for count := 0; count < workers; {
		request := CallbackQueueTryRequest(queue)
		if !ValidValue(request) {
			select {
			case <-notifications.completions:
			case <-deadline:
				t.Fatalf("no wakeup after %d requests", count)
			}
			continue
		}
		InvocationQueueTry(completions)
		binding := CallbackRequestBinding(request)
		if binding < 0 || binding >= workers || seen[binding] || CallbackRequestArgumentCount(request) != 1 || ValueIntegerBits(CallbackRequestArgument(request, 0)) != uint64(binding) {
			t.Fatalf("unexpected callback binding %d", binding)
		}
		seen[binding] = true
		response := NewCallbackCompletion(request)
		CallbackCompletionAppend(response, ValueOf(binding+1))
		if !CallbackCompletionFinish(response) {
			t.Fatal("response rejected")
		}
		count++
	}
	for range workers {
		select {
		case success := <-results:
			if !success {
				t.Fatal("callback result returned to wrong caller")
			}
		case <-deadline:
			t.Fatal("callback did not return")
		}
	}
}

func TestCallbackQueueUnblocksPendingNotification(t *testing.T) {
	for _, mode := range []string{"reply", "shutdown"} {
		t.Run(mode, func(t *testing.T) {
			completions := NewInvocationQueue(0)
			defer InvocationQueueClose(completions)
			queue, ok := callbackQueueValue(NewCallbackQueueWithCompletion(completions, 1))
			if !ok {
				t.Fatal("missing callback queue")
			}
			defer queue.Close()
			dispatched := make(chan CallResult, 1)
			go func() {
				dispatched <- queue.Dispatch(CallbackInvocation{})
			}()
			var request *PendingCallback
			select {
			case request = <-queue.requests:
			case <-time.After(5 * time.Second):
				t.Fatal("request not delivered")
			}
			if CallbackRequestBinding(ValueOf(request)) != -1 {
				t.Fatal("unbound callback matched a binding")
			}
			if mode == "reply" {
				request.Complete(CallResult{Values: Values(42)})
			} else {
				queue.Close()
			}
			select {
			case result := <-dispatched:
				if mode == "reply" {
					if result.Err != nil || len(result.Values) != 1 || result.Values[0].Int() != 42 {
						t.Fatalf("incorrect result %#v", result)
					}
				} else if result.Err == nil || !request.Canceled() {
					t.Fatal("request remained active after shutdown")
				}
			case <-time.After(5 * time.Second):
				t.Fatal("blocked notification prevented callback from returning")
			}
		})
	}
}

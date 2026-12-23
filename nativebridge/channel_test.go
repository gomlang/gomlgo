package nativebridge

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestReadyChannelInvocation(t *testing.T) {
	for _, mode := range []string{"buffered", "closed", "full-send", "closed-send", "multi", "multi-default"} {
		t.Run(mode, func(t *testing.T) {
			queue := NewInvocationQueue(1)
			defer InvocationQueueClose(queue)
			invocation := NewChannelInvocation()
			channel := make(chan int, 1)
			switch mode {
			case "buffered", "full-send", "multi", "multi-default":
				channel <- 7
			case "closed", "closed-send":
				close(channel)
			}
			switch mode {
			case "full-send", "closed-send":
				ChannelInvocationAppendSend(invocation, ValueOf(channel), ValueOf(8))
			case "multi", "multi-default":
				ChannelInvocationAppendReceive(invocation, ValueOf((chan int)(nil)))
				ChannelInvocationAppendReceive(invocation, ValueOf(channel))
			default:
				ChannelInvocationAppendReceive(invocation, ValueOf(channel))
			}
			if mode != "multi" {
				ChannelInvocationAppendDefault(invocation)
			}
			if !ChannelInvocationStart(queue, invocation) || !ChannelInvocationReady(invocation) || !InvocationQueueTry(queue) {
				t.Fatal("ready operation did not complete inline")
			}
			if ChannelInvocationStart(queue, invocation) || ChannelInvocationAppendDefault(invocation) || InvocationQueueTry(queue) {
				t.Fatal("invocation accepted a second operation")
			}
			if !ChannelInvocationWait(invocation) || ChannelInvocationPanicked(invocation) != (mode == "closed-send") {
				t.Fatal("unexpected completion")
			}
			index := ChannelInvocationIndex(invocation)
			switch mode {
			case "buffered", "multi", "multi-default":
				want := 0
				if mode == "multi" || mode == "multi-default" {
					want = 1
				}
				if index != want || !ChannelInvocationOpen(invocation) || ValueIntegerBits(ChannelInvocationValue(invocation)) != 7 {
					t.Fatal("wrong received value")
				}
			case "closed":
				if index != 0 || ChannelInvocationOpen(invocation) || !ValidValue(ChannelInvocationValue(invocation)) || ValueIntegerBits(ChannelInvocationValue(invocation)) != 0 {
					t.Fatal("closed receive did not return the element zero value")
				}
			case "full-send":
				if index != 1 || <-channel != 7 {
					t.Fatal("blocked send did not choose default")
				}
			case "closed-send":
				if index != -1 || ValueText(ChannelInvocationPanic(invocation)) != "send on closed channel" {
					t.Fatal("closed send lost its panic")
				}
			}
		})
	}
}

func TestChannelInvocationQueueBackpressure(t *testing.T) {
	for _, capacity := range []int{0, 1} {
		queue := NewInvocationQueue(capacity)
		defer InvocationQueueClose(queue)
		completed := make(chan bool, 1)
		go func() {
			for range 2 {
				invocation := NewChannelInvocation()
				if !ChannelInvocationAppendDefault(invocation) || !ChannelInvocationStart(queue, invocation) || !ChannelInvocationReady(invocation) {
					completed <- false
					return
				}
			}
			completed <- true
		}()
		select {
		case ok := <-completed:
			if !ok {
				t.Fatal("operation did not complete")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("completion queue blocked the caller")
		}
		if !InvocationQueueWait(queue) || !InvocationQueueWait(queue) || InvocationQueueTry(queue) {
			t.Fatal("completion count mismatch")
		}
	}
}

func TestChannelInvocationBlockingSelect(t *testing.T) {
	queue := NewInvocationQueue(1)
	defer InvocationQueueClose(queue)
	for _, count := range []int{1, 2, 5} {
		channel := make(chan int, 1)
		invocation := NewChannelInvocation()
		for range count - 1 {
			ChannelInvocationAppendReceive(invocation, ValueOf((chan int)(nil)))
		}
		ChannelInvocationAppendReceive(invocation, ValueOf(channel))
		if !ChannelInvocationStart(queue, invocation) || ChannelInvocationReady(invocation) || ChannelInvocationAppendDefault(invocation) {
			t.Fatal("blocking invocation did not wait")
		}
		channel <- 23
		if !InvocationQueueWait(queue) || !ChannelInvocationReady(invocation) || ChannelInvocationIndex(invocation) != count-1 || ValueIntegerBits(ChannelInvocationValue(invocation)) != 23 {
			t.Fatal("incorrect blocking receive")
		}
	}
}

func TestChannelInvocationCancelBlockedSelect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := NewInvocationQueue(1)
		defer InvocationQueueClose(queue)
		incoming := make(chan int)
		outgoing := make(chan int)
		invocation := NewChannelInvocation()
		if !ChannelInvocationAppendReceive(invocation, ValueOf(incoming)) ||
			!ChannelInvocationAppendSend(invocation, ValueOf(outgoing), ValueOf(17)) ||
			!ChannelInvocationStart(queue, invocation) {
			t.Fatal("cannot start blocking select")
		}
		synctest.Wait()
		if ChannelInvocationReady(invocation) || InvocationQueueTry(queue) {
			t.Fatal("select completed before cancellation")
		}
		if !ChannelInvocationCancel(invocation) {
			t.Fatal("cancel failed")
		}
		synctest.Wait()
		if !ChannelInvocationReady(invocation) || ChannelInvocationIndex(invocation) != -1 ||
			!InvocationQueueTry(queue) || InvocationQueueTry(queue) {
			t.Fatal("incorrect cancellation result or notification count")
		}
		select {
		case incoming <- 1:
			t.Fatal("receive still pending after cancellation")
		case <-outgoing:
			t.Fatal("send still pending after cancellation")
		default:
		}
	})
}

func TestChannelInvocationConcurrentCancellation(t *testing.T) {
	queue := NewInvocationQueue(1)
	defer InvocationQueueClose(queue)
	for range 200 {
		invocation := NewChannelInvocation()
		ChannelInvocationAppendReceive(invocation, ValueOf(make(chan int)))
		var workers sync.WaitGroup
		workers.Go(func() {
			if !ChannelInvocationStart(queue, invocation) {
				t.Error("start failed")
			}
		})
		workers.Go(func() {
			ChannelInvocationCancel(invocation)
			ChannelInvocationCancel(invocation)
		})
		workers.Go(func() {
			if ChannelInvocationIndex(invocation) != -1 || ChannelInvocationOpen(invocation) || ChannelInvocationPanicked(invocation) {
				t.Error("canceled receive committed")
			}
		})
		workers.Wait()
		if !ChannelInvocationWait(invocation) || !ChannelInvocationReady(invocation) || ChannelInvocationIndex(invocation) != -1 || !InvocationQueueWait(queue) {
			t.Fatal("canceled operation failed to complete")
		}
	}
}

func BenchmarkChannelInvocation(b *testing.B) {
	for _, mode := range []string{"receive", "send", "default", "select", "cancel"} {
		b.Run(mode, func(b *testing.B) {
			queue := NewInvocationQueue(1)
			defer InvocationQueueClose(queue)
			channel := make(chan int, 1)
			ref := ValueOf(channel)
			value := ValueOf(17)
			b.ReportAllocs()
			for b.Loop() {
				invocation := NewChannelInvocation()
				switch mode {
				case "receive":
					channel <- 17
					ChannelInvocationAppendReceive(invocation, ref)
				case "select":
					channel <- 17
					ChannelInvocationAppendReceive(invocation, ValueOf((chan int)(nil)))
					ChannelInvocationAppendReceive(invocation, ref)
				case "send":
					ChannelInvocationAppendSend(invocation, ref, value)
				case "default":
					ChannelInvocationAppendReceive(invocation, ref)
					ChannelInvocationAppendDefault(invocation)
				case "cancel":
					ChannelInvocationAppendReceive(invocation, ref)
				}
				if !ChannelInvocationStart(queue, invocation) {
					b.Fatal("invocation rejected")
				}
				if mode == "cancel" {
					ChannelInvocationCancel(invocation)
				}
				if !InvocationQueueWait(queue) || ChannelInvocationPanicked(invocation) {
					b.Fatal("invocation failed")
				}
				if mode == "send" && <-channel != 17 {
					b.Fatal("wrong value")
				}
			}
		})
	}
}

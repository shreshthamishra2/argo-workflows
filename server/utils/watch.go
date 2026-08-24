package utils

import (
	"context"
	"io"

	"google.golang.org/grpc/codes"
	apierr "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/watch"
)

// RelayWatchEvents forwards events of type T from watcher to send until the context is done or the watch closes.
// Any failure is converted into a gRPC status error.
func RelayWatchEvents[T any, PT interface {
	*T
	runtime.Object
}](ctx context.Context, watcher watch.Interface, send func(eventType watch.EventType, object PT) error) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, open := <-watcher.ResultChan():
			if !open {
				return ToStatusError(io.EOF, codes.ResourceExhausted)
			}
			object, ok := event.Object.(PT)
			if !ok {
				return ToStatusError(apierr.FromObject(event.Object), codes.Internal)
			}
			if err := send(event.Type, object); err != nil {
				return ToStatusError(err, codes.Internal)
			}
		}
	}
}

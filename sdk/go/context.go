package audit

import "context"

type contextKey int

const (
	actorKey    contextKey = iota
	metadataKey contextKey = iota
	clientKey   contextKey = iota
)

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorKey, &actor)
}

func ActorFromCtx(ctx context.Context) *Actor {
	a, _ := ctx.Value(actorKey).(*Actor)
	return a
}

func WithMetadata(ctx context.Context, meta map[string]string) context.Context {
	existing := MetadataFromCtx(ctx)
	merged := make(map[string]string, len(existing)+len(meta))
	for k, v := range existing {
		merged[k] = v
	}
	for k, v := range meta {
		merged[k] = v
	}
	return context.WithValue(ctx, metadataKey, merged)
}

func MetadataFromCtx(ctx context.Context) map[string]string {
	m, _ := ctx.Value(metadataKey).(map[string]string)
	if m == nil {
		return map[string]string{}
	}
	return m
}

func WithClient(ctx context.Context, client *Client) context.Context {
	return context.WithValue(ctx, clientKey, client)
}

func ClientFromCtx(ctx context.Context) *Client {
	c, _ := ctx.Value(clientKey).(*Client)
	return c
}

func mergeMetadata(base, src map[string]string) map[string]string {
	if len(base) == 0 && len(src) == 0 {
		return nil
	}
	out := make(map[string]string, len(base)+len(src))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range src {
		out[k] = v
	}
	return out
}

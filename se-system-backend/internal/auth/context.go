package auth

import "context"

type claimsContextKey struct{}

// WithClaims 负责把认证 Claims 写入请求上下文，供服务层统一读取当前用户会话信息。
func WithClaims(ctx context.Context, claims *Claims) context.Context {
	if claims == nil {
		return ctx
	}

	return context.WithValue(ctx, claimsContextKey{}, claims)
}

// ClaimsFromContext 负责从请求上下文中读取认证 Claims。
func ClaimsFromContext(ctx context.Context) (*Claims, bool) {
	if ctx == nil {
		return nil, false
	}

	claims, ok := ctx.Value(claimsContextKey{}).(*Claims)
	if !ok || claims == nil {
		return nil, false
	}

	return claims, true
}

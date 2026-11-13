package service

import "context"

type sessionUserContextKey struct{}

// WithSessionUser 负责把本次请求已校验的最新会话用户写入上下文，供服务层复用。
func WithSessionUser(ctx context.Context, user *AuthUser) context.Context {
	if user == nil || user.ID == 0 {
		return ctx
	}
	return context.WithValue(ctx, sessionUserContextKey{}, user)
}

// SessionUserFromContext 负责读取本次请求已校验的最新会话用户。
func SessionUserFromContext(ctx context.Context) (*AuthUser, bool) {
	user, ok := ctx.Value(sessionUserContextKey{}).(*AuthUser)
	return user, ok && user != nil && user.ID > 0
}

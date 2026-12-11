package rest

import "sync"

// TokenStorage 保管当前令牌对。登录/刷新/选租户等签发路径成功且
// access_token 非空时自动写入；logout / logout-all 成功后自动清空；
// 之后所有需认证请求自动附 Authorization: Bearer。
// 服务端进程可换成自有实现（如从请求上下文取用户会话）。
type TokenStorage interface {
	Get() (accessToken, refreshToken string)
	Set(accessToken, refreshToken string)
	Clear()
}

// MemoryTokenStorage 是进程内内存实现（默认）。
type MemoryTokenStorage struct {
	mu              sync.Mutex
	access, refresh string
}

func NewMemoryTokenStorage() *MemoryTokenStorage { return &MemoryTokenStorage{} }

func (s *MemoryTokenStorage) Get() (string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.access, s.refresh
}

func (s *MemoryTokenStorage) Set(access, refresh string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.access, s.refresh = access, refresh
}

func (s *MemoryTokenStorage) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.access, s.refresh = "", ""
}

// Package service 编排 store 与业务包，实现跨实体的研究工作流。
// 所有状态机流转、幂等导入、冻结快照与裁决版本校验都在此收敛。
package service

import (
	"task258-muralpigment/internal/store"
)

// Service 持有持久化句柄，对外提供领域操作。
type Service struct {
	store *store.Store
}

// New 构造一个 Service。
func New(s *store.Store) *Service {
	return &Service{store: s}
}

// Store 暴露底层存储，供需要直接读写的场景使用。
func (svc *Service) Store() *store.Store {
	return svc.store
}

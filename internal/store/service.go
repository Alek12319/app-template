package store

import (
	"encoding/json"
	"fmt"
)

// StoreService 为前端提供键值持久化能力（通过 Wails bindings 暴露）。
//
// bucket 相当于命名空间（如 "settings"），推荐按业务域划分；
// key 为命名空间内的唯一标识；value 可为任意可 JSON 序列化的数据。
type StoreService struct {
	backend Store
}

// NewService 基于一个已创建好的 Store 创建存储服务。
// 通常传入 NewDefaultStore(config.AppName) 的结果，同一个 Store 也会交给其他 Go 包直接读写。
func NewService(backend Store) *StoreService {
	return &StoreService{backend: backend}
}

// Get 获取指定 key 的值；key 不存在时返回 nil（不算错误）。
func (s *StoreService) Get(bucket, key string) (any, error) {
	raw, ok, err := s.backend.Get(bucket, key)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, fmt.Errorf("解析 %s/%s 失败: %w", bucket, key, err)
	}
	return value, nil
}

// Put 写入（或覆盖）一个 key。
func (s *StoreService) Put(bucket, key string, value any) error {
	return s.backend.Put(bucket, key, value)
}

// Delete 删除一个 key（key 不存在时静默返回）。
func (s *StoreService) Delete(bucket, key string) error {
	return s.backend.Delete(bucket, key)
}

// Keys 列出 bucket 内全部 key（按字典序）。
func (s *StoreService) Keys(bucket string) ([]string, error) {
	return s.backend.Keys(bucket)
}

// Package store 提供应用本地键值持久化。
//
// 当前实现为 JSONStore：每个 bucket 对应数据目录下的一个 JSON 文件，
// 读取走内存缓存，写入采用“临时文件 + 重命名”的原子写，崩溃不会损坏数据。
// 将来如需支撑海量数据，可实现同一 Store 接口替换为 bbolt 等嵌入式数据库，
// 上层调用方（StoreService / 前端）无需改动。
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
)

// Store 定义键值持久化接口。
// bucket 相当于命名空间（如 "settings"、"recent-files"），
// key 为命名空间内的唯一标识，value 为任意可 JSON 序列化的数据。
type Store interface {
	// Get 获取指定 key 的原始 JSON 值；不存在时返回 (nil, false, nil)。
	Get(bucket, key string) (json.RawMessage, bool, error)
	// Put 写入（或覆盖）一个 key。
	Put(bucket, key string, value any) error
	// Delete 删除一个 key（key 不存在时静默返回）。
	Delete(bucket, key string) error
	// Keys 返回 bucket 内全部 key（按字典序）。
	Keys(bucket string) ([]string, error)
	// Close 关闭存储。
	Close() error
}

// bucketNameLimit 限制 bucket 名，防止路径穿越等非法输入。
var bucketNameLimit = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// JSONStore 是基于 JSON 文件的 Store 实现。
type JSONStore struct {
	mu      sync.Mutex
	dir     string
	buckets map[string]map[string]json.RawMessage // 内存缓存，懒加载
}

// NewJSONStore 创建 JSONStore。dir 为数据目录，不存在时会自动创建。
func NewJSONStore(dir string) (*JSONStore, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}
	return &JSONStore{
		dir:     dir,
		buckets: make(map[string]map[string]json.RawMessage),
	}, nil
}

// NewDefaultStore 在用户配置目录下创建默认存储（<配置目录>/<appName>/store）。
// Windows 下即 %AppData%\<appName>\store。
func NewDefaultStore(appName string) (*JSONStore, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("获取用户配置目录失败: %w", err)
	}
	return NewJSONStore(filepath.Join(base, appName, "store"))
}

func (s *JSONStore) Get(bucket, key string) (json.RawMessage, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.loadBucketLocked(bucket)
	if err != nil {
		return nil, false, err
	}
	raw, ok := data[key]
	if !ok {
		return nil, false, nil
	}
	// 返回副本，防止调用方修改缓存
	out := make(json.RawMessage, len(raw))
	copy(out, raw)
	return out, true, nil
}

func (s *JSONStore) Put(bucket, key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.loadBucketLocked(bucket)
	if err != nil {
		return err
	}
	data[key] = raw
	return s.flushBucketLocked(bucket, data)
}

func (s *JSONStore) Delete(bucket, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.loadBucketLocked(bucket)
	if err != nil {
		return err
	}
	if _, ok := data[key]; !ok {
		return nil
	}
	delete(data, key)
	return s.flushBucketLocked(bucket, data)
}

func (s *JSONStore) Keys(bucket string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.loadBucketLocked(bucket)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys, nil
}

// Close 关闭存储。JSONStore 每次写入均已同步落盘，无需额外处理。
func (s *JSONStore) Close() error {
	return nil
}

// loadBucketLocked 加载 bucket 到缓存，调用方须持有锁。
func (s *JSONStore) loadBucketLocked(bucket string) (map[string]json.RawMessage, error) {
	if !bucketNameLimit.MatchString(bucket) {
		return nil, fmt.Errorf("非法的 bucket 名: %q（仅允许字母、数字、-、_）", bucket)
	}
	if data, ok := s.buckets[bucket]; ok {
		return data, nil
	}

	data := make(map[string]json.RawMessage)
	raw, err := os.ReadFile(s.bucketPath(bucket))
	switch {
	case err == nil:
		if err := json.Unmarshal(raw, &data); err != nil {
			return nil, fmt.Errorf("解析 %s 数据失败: %w", bucket, err)
		}
	case os.IsNotExist(err):
		// 首次访问，bucket 文件尚未创建，使用空数据
	default:
		return nil, fmt.Errorf("读取 %s 数据失败: %w", bucket, err)
	}

	s.buckets[bucket] = data
	return data, nil
}

// flushBucketLocked 将 bucket 原子写盘，调用方须持有锁。
// 先写临时文件再重命名，避免写入中途崩溃导致数据文件损坏。
func (s *JSONStore) flushBucketLocked(bucket string, data map[string]json.RawMessage) error {
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化 %s 数据失败: %w", bucket, err)
	}

	path := s.bucketPath(bucket)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return fmt.Errorf("写入 %s 失败: %w", bucket, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("替换 %s 失败: %w", bucket, err)
	}
	return nil
}

func (s *JSONStore) bucketPath(bucket string) string {
	return filepath.Join(s.dir, bucket+".json")
}

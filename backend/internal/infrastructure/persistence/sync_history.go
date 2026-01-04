package persistence

import (
	"k8s-file-sync/internal/domain/entity"
	"sync"
	"time"
)

// SyncHistoryStore 同步历史存储（内存实现）
type SyncHistoryStore struct {
	mu      sync.RWMutex
	records []*entity.FileSyncTask
	maxSize int
}

var (
	historyStore *SyncHistoryStore
	once         sync.Once
)

// GetSyncHistoryStore 获取同步历史存储单例
func GetSyncHistoryStore() *SyncHistoryStore {
	once.Do(func() {
		historyStore = &SyncHistoryStore{
			records: make([]*entity.FileSyncTask, 0),
			maxSize: 100, // 最多保存100条记录
		}
	})
	return historyStore
}

// Add 添加同步记录
func (s *SyncHistoryStore) Add(task *entity.FileSyncTask) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 如果超过最大容量，移除最旧的记录
	if len(s.records) >= s.maxSize {
		s.records = s.records[1:]
	}

	s.records = append(s.records, task)
}

// GetAll 获取所有同步记录（按时间倒序）
func (s *SyncHistoryStore) GetAll() []*entity.FileSyncTask {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 返回倒序的副本
	result := make([]*entity.FileSyncTask, len(s.records))
	for i, j := 0, len(s.records)-1; j >= 0; i, j = i+1, j-1 {
		result[i] = s.records[j]
	}

	return result
}

// GetByTimeRange 按时间范围获取记录
func (s *SyncHistoryStore) GetByTimeRange(start, end time.Time) []*entity.FileSyncTask {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*entity.FileSyncTask
	for i := len(s.records) - 1; i >= 0; i-- {
		record := s.records[i]
		if record.CreatedAt.After(start) && record.CreatedAt.Before(end) {
			result = append(result, record)
		}
	}

	return result
}

// Clear 清空所有记录
func (s *SyncHistoryStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = make([]*entity.FileSyncTask, 0)
}


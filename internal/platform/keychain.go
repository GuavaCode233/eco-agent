// Package platform 封裝 OS 差異（金鑰庫、活動偵測、關機事件等）。
//
// 本檔提供系統金鑰庫抽象。依 v12 §1 / §4.4.2：Refresh Token 必須存系統金鑰庫
// （Windows DPAPI／macOS Keychain），不寫純文字檔。正式進入點以 NewOSKeychain() 取得
// 依平台分派的真實實作；MemoryKeychain 只供 demo、單元測試與無原生金鑰庫的平台使用。
package platform

import (
	"errors"
	"sync"
)

// ErrKeychainNotFound 表示金鑰庫中不存在指定的鍵。
var ErrKeychainNotFound = errors.New("platform: keychain key not found")

// Keychain 抽象系統金鑰庫的讀寫刪。
//
// 實作（以 build tag 分平台，皆由 NewOSKeychain() 回傳）：
//   - Windows：keychain_windows.go，DPAPI（CryptProtectData/CryptUnprotectData）逐鍵加密後
//     落地 %LOCALAPPDATA%\eco-agent\credentials.dat。
//   - macOS：keychain_darwin.go，Keychain Services（cgo 呼叫 Security.framework）。
//   - 其他平台：keychain_other.go，fallback 到 MemoryKeychain 並記 log 警告。
type Keychain interface {
	// Get 讀取指定鍵的值；不存在時回傳 ErrKeychainNotFound。
	Get(key string) (string, error)
	// Set 寫入（或覆寫）指定鍵的值。
	Set(key, value string) error
	// Delete 刪除指定鍵；鍵不存在視為成功（冪等）。
	Delete(key string) error
}

// MemoryKeychain 為記憶體版金鑰庫，供各步驟 demo、單元測試與無原生金鑰庫的平台使用。
//
// MOCK: 不落磁碟、不加密，重啟即清空。真實金鑰庫（NewOSKeychain）會跨重啟持久保存
// Refresh Token；使用本 mock 時，重啟後須重新綁定（demo 走 mock 綁定自動補回）。
type MemoryKeychain struct {
	mu    sync.RWMutex
	items map[string]string
}

// NewMemoryKeychain 建立空的記憶體金鑰庫。
func NewMemoryKeychain() *MemoryKeychain {
	return &MemoryKeychain{items: make(map[string]string)}
}

// Get 實作 Keychain。
func (m *MemoryKeychain) Get(key string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.items[key]
	if !ok {
		return "", ErrKeychainNotFound
	}
	return v, nil
}

// Set 實作 Keychain。
func (m *MemoryKeychain) Set(key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[key] = value
	return nil
}

// Delete 實作 Keychain（冪等）。
func (m *MemoryKeychain) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, key)
	return nil
}

// 確保 MemoryKeychain 滿足 Keychain 介面。
var _ Keychain = (*MemoryKeychain)(nil)

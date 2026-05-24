package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Store interface {
	Get(ctx context.Context, key string) (string, error)
	Put(ctx context.Context, key string, value string) (bool, error)
	Delete(ctx context.Context, key string) error
	List(ctx context.Context) ([]string, error)
}

type MapStore struct {
	mu      sync.RWMutex
	storage map[string]string
}

type JsonStore struct {
	mu   sync.RWMutex
	path string
}

func (m *MapStore) Get(ctx context.Context, key string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	val, ok := m.storage[key]
	if !ok {
		return "", fmt.Errorf("key not present!, try inserting first")
	}
	return val, nil
}

func (j *JsonStore) Get(ctx context.Context, key string) (string, error) {
	j.mu.RLock()
	defer j.mu.RUnlock()

	path := filepath.Join(j.path, "store.json")

	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("Error read the json file %v", err)
	}
	m := make(map[string]string)
	galat := json.Unmarshal(raw, &m)
	if galat != nil {
		return "", fmt.Errorf("Failed to parse json file into map")
	}

	val, ok := m[key]
	if !ok {
		return "", fmt.Errorf("key not present!, try inserting first")
	}
	return val, nil
}

func (m *MapStore) Put(ctx context.Context, key string, val string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.storage[key] = val
	return true, nil
}

func (j *JsonStore) Put(ctx context.Context, key string, val string) (bool, error) {
	j.mu.Lock()
	defer j.mu.Unlock()

	path := filepath.Join(j.path, "store.json")
	m := make(map[string]string)
	raw, err := os.ReadFile(path)

	if err != nil {
		if os.IsNotExist(err) {
			//m stays empty
		} else {
			return false, fmt.Errorf("Error in reading the file, %v", err)
		}
	} else {
		galat := json.Unmarshal(raw, &m)
		if galat != nil {
			return false, fmt.Errorf("Failed to parse json file into map")
		}
	}

	m[key] = val
	data, galat := json.Marshal(m)
	if galat != nil {
		return false, fmt.Errorf("Failed to parse the map into json file")
	}

	e := os.WriteFile(path, data, 0644)
	if e != nil {
		return false, fmt.Errorf("Error writing to the file")
	}
	return true, nil
}

func (m *MapStore) Delete(ctx context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.storage, key)
	return nil
}

func (j *JsonStore) Delete(ctx context.Context, key string) error {
	j.mu.Lock()
	defer j.mu.Unlock()

	path := filepath.Join(j.path, "store.json")
	m := make(map[string]string)
	raw, err := os.ReadFile(path)

	if err != nil {
		if os.IsNotExist(err) {
			return nil
		} else {
			return fmt.Errorf("Error in reading the file, %v", err)
		}
	} else {
		galat := json.Unmarshal(raw, &m)
		if galat != nil {
			return fmt.Errorf("Failed to parse json file into map")
		}
	}

	delete(m, key)
	data, galat := json.Marshal(m)
	if galat != nil {
		return fmt.Errorf("Failed to parse the map into json file")
	}

	e := os.WriteFile(path, data, 0644)
	if e != nil {
		return fmt.Errorf("Error writing to the file")
	}
	return nil
}

func (m *MapStore) List(ctx context.Context) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var ls []string

	for v := range m.storage {
		ls = append(ls, v)
	}
	return ls, nil
}

func (j *JsonStore) List(ctx context.Context) ([]string, error) {
	j.mu.RLock()
	defer j.mu.RUnlock()

	path := filepath.Join(j.path, "store.json")
	m := make(map[string]string)
	raw, err := os.ReadFile(path)
	var ls []string
	if err != nil {
		if os.IsNotExist(err) {
			return ls, fmt.Errorf("Error in reading the file, %v", err)
		} else {
			return ls, fmt.Errorf("Error in reading the file, %v", err)
		}
	} else {
		galat := json.Unmarshal(raw, &m)
		if galat != nil {
			return ls, fmt.Errorf("Failed to parse json file into map")
		}
	}

	for v := range m {
		ls = append(ls, v)
	}
	return ls, nil
}

func main() {
	ctx := context.TODO()
	j := JsonStore{
		path: ".",
	}

	m := MapStore{
		storage: make(map[string]string),
	}

	_, err := j.Put(ctx, "tushar", "agrahari")
	if err != nil {
		println("failed to write")
	}

	_, e := m.Put(ctx, "tushar", "agrahari")
	if e != nil {
		println("failed to write")
	}
}

package internal

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

type generatedFile struct {
	RelativePath string
	Data         []byte
	Perm         os.FileMode
}

type generatedDir struct {
	root string
}

func newGeneratedDir(root string) (*generatedDir, error) {
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, fmt.Errorf("create target dir %s: %w", root, err)
	}
	return &generatedDir{root: root}, nil
}

func (d *generatedDir) path(relativePath string) string {
	return filepath.Join(d.root, relativePath)
}

func (d *generatedDir) Write(relativePath string, data []byte, perm os.FileMode) error {
	path := d.path(relativePath)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create target dir %s: %w", filepath.Dir(path), err)
	}
	if err := writeFileIfChanged(path, data, perm); err != nil {
		return fmt.Errorf("write generated file %s: %w", path, err)
	}
	return nil
}

func (d *generatedDir) WriteAll(files ...generatedFile) error {
	for _, file := range files {
		if err := d.Write(file.RelativePath, file.Data, file.Perm); err != nil {
			return err
		}
	}
	return nil
}

// SyncFingerprint 只在"文件由生成器管理且未被手改"时写入.
// 返回 (跳过, error): 跳过为 true 表示检测到用户手改, 本轮没有覆盖.
func (d *generatedDir) SyncFingerprint(relativePath string, body []byte, perm os.FileMode) (bool, error) {
	path := d.path(relativePath)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return false, fmt.Errorf("create target dir %s: %w", filepath.Dir(path), err)
	}

	generatedContent := withFingerprint(body)
	existingContent, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, d.writeDirect(path, generatedContent, perm)
	}
	if err != nil {
		return false, fmt.Errorf("read generated file %s: %w", path, err)
	}
	if bytes.Equal(existingContent, generatedContent) {
		return false, nil
	}
	if bytes.Equal(existingContent, body) {
		return false, d.writeDirect(path, generatedContent, perm)
	}

	existingBody, recordedHash, ok := splitFingerprint(existingContent)
	if !ok || hashContent(existingBody) != recordedHash {
		// 文件被用户改过. 生成器不覆盖, 但调用方必须说出来:
		// 静默跳过会让用户以为生成器"没更新", 实际上是自己手改的内容挡住了新版本.
		return true, nil
	}
	return false, d.writeDirect(path, generatedContent, perm)
}

func (d *generatedDir) writeDirect(path string, data []byte, perm os.FileMode) error {
	if err := os.WriteFile(path, data, perm); err != nil {
		return fmt.Errorf("write generated file %s: %w", path, err)
	}
	return nil
}

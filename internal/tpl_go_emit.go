package internal

import (
	"os"
	"path/filepath"
)

func (g *GoGenerator) Generate(schema *TplSchema) error {
	targetDir := filepath.Join(g.Config.GoDir, "sb")
	dir, err := newGeneratedDir(targetDir)
	if err != nil {
		return err
	}
	if err := removeLegacyGoLayoutFiles(targetDir); err != nil {
		return err
	}
	if err := removeStaleGoAPIFiles(targetDir, schema.Apis); err != nil {
		return err
	}

	files, err := g.renderGoFiles(schema)
	if err != nil {
		return err
	}
	// 先把整包源码做类型检查, 再落盘: 生成期的名字冲突必须在这里暴露,
	// 而不是留给使用方的 `go build`.
	if err := validateGoPackage(generatedFileMap(files)); err != nil {
		return err
	}

	for _, file := range files {
		if isAPIStubFile(file.RelativePath) {
			skipped, err := dir.SyncFingerprint(file.RelativePath, file.Data, file.Perm)
			if err != nil {
				return err
			}
			if skipped {
				g.Config.warnf("跳过未覆盖的 stub %s: 文件已被手动修改, 生成内容与磁盘不一致", file.RelativePath)
			}
			continue
		}
		if err := dir.Write(file.RelativePath, file.Data, file.Perm); err != nil {
			return err
		}
	}
	return nil
}

// isAPIStubFile 判断是否为"用户可编辑"的 API stub 文件.
// 这类文件带指纹保护, 用户改过内容后生成器不再覆盖.
func isAPIStubFile(name string) bool {
	return len(name) > 4 && name[:4] == "api." && name != "api._.go"
}

// goSourceDraft 是尚未规范化与落盘的 Go 源码草稿.
type goSourceDraft struct {
	name string
	body string
}

// renderGoFiles 渲染并规范化所有 Go 产物, 返回待落盘文件列表.
func (g *GoGenerator) renderGoFiles(schema *TplSchema) ([]generatedFile, error) {
	drafts := []goSourceDraft{
		{name: "runtime.go", body: renderGoRuntimeSource()},
		{name: "schema.gen.go", body: g.renderSchemaFile(schema)},
	}
	if len(schema.Apis) > 0 {
		for _, api := range schema.Apis {
			drafts = append(drafts, goSourceDraft{name: "api." + api.Name + ".go", body: string(g.renderAPIStub(api))})
		}
		drafts = append(drafts,
			goSourceDraft{name: "api._.go", body: g.renderAPIFile(schema.Apis)},
			goSourceDraft{name: "rpc.go", body: g.renderRPCFile(schema.Apis)},
		)
	}

	files := make([]generatedFile, 0, len(drafts))
	for _, draft := range drafts {
		final, err := finalizeGoSource(draft.name, []byte(draft.body))
		if err != nil {
			return nil, err
		}
		files = append(files, generatedFile{RelativePath: draft.name, Data: final, Perm: 0644})
	}
	return files, nil
}

// generatedFileMap 把文件列表转成 name -> content 视图, 供类型检查使用.
func generatedFileMap(files []generatedFile) map[string][]byte {
	out := make(map[string][]byte, len(files))
	for _, file := range files {
		out[file.RelativePath] = file.Data
	}
	return out
}

func removeStaleGoAPIFiles(targetDir string, apis []TplApi) error {
	active := make(map[string]struct{}, len(apis))
	for _, api := range apis {
		active["api."+api.Name+".go"] = struct{}{}
	}

	matches, err := filepath.Glob(filepath.Join(targetDir, "api.*.go"))
	if err != nil {
		return err
	}
	for _, match := range matches {
		name := filepath.Base(match)
		if name == "api._.go" {
			continue
		}
		if _, ok := active[name]; ok {
			continue
		}
		if err := removeFingerprintManagedFile(match); err != nil {
			return err
		}
	}

	if len(apis) != 0 {
		return nil
	}
	for _, name := range []string{"api._.go", "rpc.go"} {
		if err := os.Remove(filepath.Join(targetDir, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func removeFingerprintManagedFile(path string) error {
	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	body, recordedHash, ok := splitFingerprint(content)
	if !ok || hashContent(body) != recordedHash {
		return nil
	}
	return os.Remove(path)
}

func removeLegacyGoLayoutFiles(targetDir string) error {
	if err := os.RemoveAll(filepath.Join(targetDir, "rt")); err != nil {
		return err
	}
	patterns := []string{
		filepath.Join(targetDir, "type.go"),
		filepath.Join(targetDir, "enum.go"),
		filepath.Join(targetDir, "struct_*.go"),
	}
	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return err
		}
		for _, match := range matches {
			if err := os.Remove(match); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}

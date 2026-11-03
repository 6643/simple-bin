# Implementation

本文档描述当前仓库实现落点、目录结构和验证入口.  
协议规则、wire format 和规范编码要求以 [PROTOCOL.md](PROTOCOL.md) 为准.  
本文件是实现说明, 不构成协议约束.

## 1. 目标

- 说明当前仓库如何承载 `sb` 协议实现.
- 说明哪些目录是源码, 哪些目录是示例生成结果.
- 给出当前主链路的验证入口.

## 2. 目录结构

### 2.1 手写源码

- `main.go`: CLI 入口
- `internal/`: 解析器、语义分析、生成器模板和相关测试; 解析、语义、Go/TS 生成和文档生成均按职责拆分到同名前缀文件
- `grammar.peg`: 语法设计参考文档, 不参与当前解析实现
- `PROTOCOL.md`: 协议规范
- `README.md`: 使用概览

### 2.2 仓库内示例生成结果

- `demo/all_rules.sb`: 仓库内保留的规则总览样例
- `demo/README.md`: 规则样例覆盖说明

### 2.3 仓库内 fixture

- `fixtures/schema.sb`: fixture 生成所用的 schema
- `fixtures/go/sb/`: Go fixture 与测试资产
- `fixtures/ts/sb/`: TypeScript fixture 与测试资产

### 2.4 关键实现落点

- Go runtime: `fixtures/go/sb/runtime.go`
- TypeScript runtime: `fixtures/ts/sb/type.ts`
- Go 生成器: `internal/tpl_go_*.go`
- Go runtime 模板: `internal/tpl_go_runtime_*.go.txt`
- Go 产物后处理: `internal/go_source.go`, `internal/go_typecheck.go`
- TypeScript 生成器: `internal/tpl_ts_*.go`
- 语义层校验: `internal/semantic_*.go`
- 文档生成器: `internal/tpl_doc_*.go`

## 3. 生成链路

当前生成命令:

```bash
go run . -go ./out/go -ts ./out/ts -tag bson,json ./demo/all_rules.sb
```

说明:

- 生成器输出目录由 `-go` 和 `-ts` 参数决定.
- `demo/` 只用于规则样例说明.
- 当前仓库保留的生成产物与测试资产位于 `fixtures/`.
- 根目录不再保留额外的 `go/`、`ts/`、`aaa.sb` fixture.

## 4. 验证入口

### 4.1 Go

- `go test ./internal`
- `go test ./fixtures/go/sb`

### 4.2 TypeScript

- `node --test fixtures/ts/sb`
- 类型检查 (需本地有 `@types/node`): `tsc --noEmit --strict --allowImportingTsExtensions --target es2022 --module esnext --moduleResolution bundler --types node fixtures/ts/sb/*.ts`

说明:

- TS 产物直接由 `node` 的类型剥离运行, 不使用 bundler, 也不依赖 `bun`.
- 因此所有生成物的相对 import 必须带显式 `.ts` 后缀; 只作为类型的 `interface` 必须用 `import type` 引入.
- `--module nodenext` 不适用: `fixtures/ts/sb` 没有 `package.json`, tsc 会将其判为 CommonJS, 从而拒绝 `import.meta` 与顶层 `await`.

### 4.3 关键回归

- `fixtures/go/sb/runtime_test.go`: Go runtime 协议细节与 canonical 规则
- `fixtures/go/sb/cross_consistency_test.go`: Go 端双端一致性回归
- `fixtures/go/sb/fuzz_test.go`: header / text / struct 解码的 fuzz 兜底, 保证任意输入不 panic
- `fixtures/ts/sb/runtime.test.ts`: TS runtime 协议细节与 canonical 规则
- `fixtures/ts/sb/cross_consistency.test.ts`: TS 侧驱动的双端一致性回归
- `internal/fixture_sync_test.go`: 校验仓库内 fixture 产物与生成器输出逐字节一致
- `internal/ts_typecheck_test.go`: 校验 TS 导出面唯一、import 目标存在且带 `.ts` 后缀

fuzz 入口:

```bash
go test ./fixtures/go/sb -run XXX -fuzz FuzzGetSim -fuzztime 30s
```

## 5. 生成期校验

生成器不做"拼字符串直接落盘", 而是先把整包源码当作真实程序校验一遍:

1. `internal/go_source.go`: 剥除历史 compile hack, 按实际使用裁剪 import, `gofmt` 格式化.
2. `internal/go_typecheck.go`: 用 `go/types` 对整包做类型检查, 名字冲突在生成期报错.
3. `internal/semantic_codegen_names.go` / `semantic_cycles.go`: 在语义阶段拦住
   `PascalCase` / `SnakeCase` 归一后的重名, 以及与 runtime 符号的撞名, 并拒绝结构体字段引用环.

结构体字段引用环必须拒绝, 因为它同时会触发三种问题:

- Go 侧生成物包级初始化 `initialization cycle`;
- TS 侧生成物循环 import 导致运行期 TDZ;
- 协议本身没有嵌套深度上限, 恶意深嵌套会打爆解码端栈.

## 6. 文档边界

- [PROTOCOL.md](PROTOCOL.md) 只描述协议规则和规范编码要求.
- 本文档只描述当前仓库中的实现映射、目录落点和验证入口.
- 当目录结构、测试入口、生成命令变化时, 优先更新本文档.

## 7. 语法真相源

- `grammar.peg` 仅作设计参考, 不参与当前解析实现.
- 当前语法真相源是:
  - `internal/lexer_scanner.go`
  - `internal/parser_core.go`
  - `internal/parser_schema.go`
  - `internal/parser_struct.go`
  - `internal/parser_enum.go`
  - `internal/parser_api.go`
  - `internal/parser_type.go`
  - `internal/parser_schema_test.go`
- 当语法边界发生变化时, 应先更新实现与测试, 再决定是否同步更新 `grammar.peg`.

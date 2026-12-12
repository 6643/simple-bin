# sb 协议规范

> 状态: 当前默认协议实现  
> 兼容性: 与仓库早期实现不兼容, 旧版生成链路已删除  
> 目的: 描述当前默认生成器的 wire format 与约束

## 1. 范围

本规范描述当前结构体、基础类型、递归 `list<T>` 与 `map<K, V>` 的二进制编码规则. 不讨论:

- 向后兼容
- pointer / offset / 随机访问
- 部分读取
- `list<T>` / `map<K, V>` 之外的新类型系统能力

约束前提:

- 永远完整编解码
- 仍然是固定 schema
- 结构字段顺序仍然由 schema 决定
- 所有字段 body 按 schema 顺序交错编码, 不引入 pointer

## 2. 目标

- 对零值字段做到“尽量不传”
- 对 `text` / `bin` / `list<T>` / `map<K, V>` 做紧凑编码
- 保留 `sb` 当前“顺序读写、实现简单、生成代码直接”的特点

## 3. 非目标

- 不追求自描述
- 不支持未知字段保留
- 不引入字段编号
- 不做 FlatBuffers 式 offset 访问

## 4. 默认值

字段默认值定义如下:

- `bool`: `false`
- `i8/u8/i16/u16/i32/u32/i64/u64`: `0`
- `f32/f64`: `0.0`
- `enum`: schema 中第一个枚举项
- `text`: `""`
- `bin`: 空字节串
- `list<T>`: 空列表
- `map<K, V>`: 空映射
- `struct`: 所有字段都为默认值
- `T | nil`: null

说明:

- `f32/f64` 接受 `-0.0` 在编码时被视为零值并被规范化为 `0.0`
- Go 中 `nil slice` 与空 slice 在 wire 上等价
- 可空 `text`、`bin`、`list`、`map` 的 nil 与空值在 wire 上等价, 解码时规范化为空值
- 可空标量、enum、struct 的 nil 与显式默认值不同, 通过 nullable bitmap 区分
- `enum` 默认值按 schema 第一项判断; 如果第一项的数值不是 `0`, 则用户态传入的 `0` 在默认值判断、相等性判断和 list bitmap 判定时都要先归一化到该默认枚举值, 但 wire 上仍然只表现为“默认值 => tag/bitmap 为 0, 不写 body”
- 非 nullable `struct` 的 wire 只区分“零值 struct”与“非零 struct”; Go 的 `nil` 指针与全默认字段 struct, 以及 TypeScript 的 `null` / `undefined` 与全默认对象, 在 wire 上都等价于零值 struct

## 5. 总体布局

一个结构体编码为:

```text
nullable_bitmap? + header + body
```

其中:

- `header`: 逐字段写入 tag bit, 定长且可预先算出字节数
- `body`: 按 **schema 字段顺序** 依次写入每个字段的实际内容
- `nullable_bitmap`: 仅当存在可空标量、enum 或 struct 字段时出现

不使用 pointer / offset.

说明: body 是**按 schema 顺序逐字段交错写入**的, 而不是"先集中写定宽字段, 再集中写变长字段".
也就是说, 给定 header 之后, 解码端只需顺序遍历 schema 字段, 每个字段自己知道自己该读多少字节,
无需回填和跳转. 这个性质是"不做随机访问"的前提.

例如 schema 为 `{a text, b u32, c text, d u8}` 时, body 顺序是
`a body -> b body -> c body -> d body`, 其中 `b` 的 4 字节夹在两段 text 之间.

## 6. 字段分类与 tag 宽度

### 6.1 `bool`

`bool` 直接用 `1 bit` 表示值, 不进入 body:

- `0 = false`
- `1 = true`

这不是“零值省略 + body”的模式, 而是直接把值编码在 header 中.

### 6.2 定宽基础字段

包括:

- `i8/u8/i16/u16/i32/u32/i64/u64`
- `f32/f64`
- `enum`

tag 宽度都是 `1 bit`:

- `0 = 默认值, 不传 body`
- `1 = 非默认值, body 中按 schema 顺序传实际值`

### 6.3 `text`

`text` 不占 header tag, body 固定为 `u16(len) + UTF-8 bytes`. 长度是 UTF-8 编码后的字节数, 范围为 `0..65535`. 空字符串编码为两个零字节.

约束:

- `text` 的 body bytes 必须是合法 UTF-8
- 编码器必须拒绝无法表示为合法 UTF-8 的文本值
- 解码器遇到非法 UTF-8 bytes 必须直接报错

### 6.4 `bin`

`bin` 不占 header tag, body 固定为 `u16(len) + payload`.

约束:

- 单个 `bin` 字段最大长度为 `65535` (`0xFFFF`)
- 超过该上限直接视为编码错误

### 6.5 `list`

tag 宽度 `2 bit`:

- `00 = 空列表, 不传 body`
- `01 = count 使用 u8`
- `10 = 非法`
- `11 = 非法`

这里的长度表示的是**元素个数**, 不是字节数.

body 形式:

- `01`: `u8(count) + elements`

### 6.6 `map<K, V>`

map 字段使用 `2 bit` 状态, 与 `list<T>` 相同:

- `00 = 空 map, 不传 body`
- `01 = count 使用 u8`
- `10 = 非法`
- `11 = 非法`

body 布局为 `u8(count) + entries`. 每项按 `key` 后接 `value` 编码. count 范围为 `1-255`, 超过 255 项时编码失败. Go nil map 与空 map 的 wire 表示相同, TypeScript map 字段默认值为空 `Map`.

map key 仅允许 `bool`、有符号或无符号整数、`text` 与声明的 enum. 值可为任意可序列化基础类型、enum、struct、`list<T>` 或 `map<K, V>`, 也可继续递归嵌套. 裸 `nil` 不是值类型, nullable 值遵循第 9 节. 容器不能隐藏 struct 引用环.

输出前按 key 的规范化编码字节做升序字典序排列. enum key 先执行与普通 enum 相同的归一化和可赋值性检查. 若不同内存 key 归一化后产生相同 key 字节, 编码失败. 解码器拒绝重复 wire key, 但允许输入项未排序.

key 使用直接 typed-value 编码: bool 为一个字节, 整数为定宽小端, enum 为一个字节, text 使用 `u16(len) + UTF-8 bytes`. 值使用现有直接 typed-value 编码, 并递归扩展 list/map.

### 6.7 `struct`

非可空嵌套 `struct` 使用 `1 bit`:

- `0 = 零值 struct, 不传 body`
- `1 = 递归编码整个子 struct`

说明:

- 这里的“零值 struct”按语义判断, 不是按用户态表示判断
- 因此非可空 struct 的 `nil` / `null` / `undefined` 与“所有字段都为默认值”的 struct 在 wire 上必须编码成同一个 `0` 状态

可空 struct 字段使用 nullable bitmap 保留 null 与零值 struct 的差异.

### 6.8 递归类型与既有 list 编码

`.sb` 类型表达式采用 `Type := NamedType | list<Type> | map<MapKeyType, Type>`, 并可用 `| nil` 声明 nullable 值. `list<T>` 与 `map<K, V>` 可递归嵌套. 既有非 nullable scalar、enum、struct list 元素继续使用优化布局. `list<text>` 与 `list<bin>` 使用固定 `u16` 元素长度. 当 list 元素本身是 list 或 map 时, 每个元素使用递归 typed-value 编码.

nullable `text`、`bin`、`list`、`map` 与对应空值采用相同 wire 编码. nullable 标量、enum、struct 值与对应默认值采用 nullable bitmap 区分.

## 7. Header 打包规则

- 按 schema 字段顺序依次写入每个字段的 tag
- `1 bit` 字段占 1 位
- `2 bit` 字段占 2 位
- header 视为**连续 bitstream**
- 字节内按 **MSB -> LSB** 填充
- `2 bit` tag 按**高位在前**写入
- 允许单个 tag 跨字节
- `header_size = ceil(total_tag_bits / 8)`
- 最后一个字节未使用的 padding bit 必须为 `0`

结构体 nullable bitmap 紧邻普通 header 之前, 仅收录声明为 nullable 且 wire 需要区分 null 与默认值的标量、enum、struct 字段. bit 按 schema 字段顺序分配, MSB first, `1` 表示 null. 末尾未用 bit 必须为 `0`. 普通 header state 对 nullable 字段为 null 时必须为 `0`. 没有此类字段的结构体不写 bitmap.

全局 bit offset 定义:

- `byteIndex = bitOffset / 8`
- `bitIndex = 7 - (bitOffset % 8)`

也就是:

- 第 1 个 bit 写到第 1 个字节的 bit7
- 第 8 个 bit 写到第 1 个字节的 bit0
- 第 9 个 bit 写到第 2 个字节的 bit7

示意:

```text
字段1(1bit) + 字段2(2bit) + 字段3(1bit) + ...
```

说明:

- header 内部不为字段做额外对齐
- 只有整个 header 末尾允许 padding

## 8. Body 编码规则

### 8.1 写入顺序

body 严格按 schema 字段顺序写入, 每个字段独立判断:

- tag 为零值: 不写任何字节
- tag 为非零值: 立刻写入该字段自己的内容

定宽字段 (`i/u/f`, `enum`) 与变长字段 (`text`, `bin`, `list`, `struct`) 混排时互不影响:
一个变长字段结束后紧接着就是下一个字段的内容, 中间没有对齐填充, 也没有区块分隔.

编码方式:

- 小端
- 定宽类型固定宽度

### 8.3 `list` 元素编码

外层 `list<T>` 的 tag 只决定 count 的宽度.

元素按元素类型继续编码:

- `list<bool>`: count 后跟 bit-packed bool 数据
- `list<i8/u8/i16/u16/i32/u32/i64/u64/f32/f64/enum/struct>`: count 后跟“value bitmap + non-default bodies”
- `list<text>`: count 后每个元素跟固定 `u16(len) + payload`
- `list<bin>`: count 后每个元素跟固定 `u16(len) + payload`

#### 8.3.1 `list<bool>`

`list<bool>` 继续作为特殊类型处理:

```text
count + bitset
```

其中:

- bit=`0` 表示 `false`
- bit=`1` 表示 `true`

说明:

- 这已经等价于“零值省略”的最优形式
- `list<bool>` 不再引入额外的 presence bitmap 和 body

#### 8.3.2 `1-bit default-state` list

对以下 list:

- `list<i8/u8>`
- `list<i16/u16>`
- `list<i32/u32/f32>`
- `list<i64/u64/f64>`
- `list<enum>`
- `list<struct>`

编码布局为:

```text
count + value bitmap + non-default bodies
```

其中:

- `value bitmap` 每个元素占 `1 bit`
- bit=`0` 表示该元素等于默认值, 不写 body
- bit=`1` 表示该元素不等于默认值, 在 `non-default bodies` 中按顺序写入
- `bitmap_size = ceil(count / 8)`

默认值定义:

- 整数默认值为 `0`
- 浮点默认值为 `0.0`
- `enum` 默认值为 schema 第一个枚举项
- `struct` 默认值为“所有字段都为默认值”

说明:

- `list<bool>` 仍然单独走 bitset, 不包含在这里
- 这条规则统一了绝大部分 `1-bit default-state` list 的解码路径
- 对 `i8/u8/enum` 这类 `1 byte` 元素, 当默认值比例不高时, 包体可能比 dense 更大, 这是这版设计接受的取舍
- 对 `list<struct>`, 当 bitmap 中某一位为 `1` 时, 对应元素在 `non-default bodies` 中递归按 struct 规则编码

示例:

```text
list<u32> = [1, 2, 0, 0, 3]
```

若 `count` 使用 `u8`, 则:

- `count = 0x05`
- `value bitmap = 11001000 = 0xC8`
- `non-default bodies = 01 00 00 00 | 02 00 00 00 | 03 00 00 00`

因此 body 为:

```text
05 C8 01 00 00 00 02 00 00 00 03 00 00 00
```

再看 `1 byte` 元素的例子:

```text
list<i8> = [1, 2, 0, 0, 3]
```

若 `count` 使用 `u8`, 则:

- `count = 0x05`
- `value bitmap = 11001000 = 0xC8`
- `non-default bodies = 01 02 03`

因此 body 为:

```text
05 C8 01 02 03
```

说明:

- 这比 dense 编码 `05 01 02 00 00 03` 更小 `1 byte`
- 但如果默认值很少, 同样可能比 dense 更大

再看 `list<struct>` 的语义:

```text
list<Game> = [zeroGame, gameA, zeroGame, gameB]
```

若 `count` 使用 `u8`, 则:

- `count = 0x04`
- `value bitmap = 01010000 = 0x50`
- `non-default bodies = encode(gameA) | encode(gameB)`

也就是:

```text
04 50 encode(gameA) encode(gameB)
```

其中 `zeroGame` 表示“所有字段都为默认值”的 `Game`.

`list<text>` 与 `list<bin>` 在 count 后逐项写入固定 `u16(len) + payload`, 空项也写两个零长度字节.

## 9. 规范编码要求

必须使用规范编码, 包括 canonical count 状态、默认值 bitmap 和零 padding.

### 9.1 定宽字段

- 默认值必须写 tag=`0`
- 非默认值必须写 tag=`1` 并在 body 传实际值

### 9.2 `text`

- 固定写 `u16(len) + UTF-8 bytes`, 长度使用小端
- `len` 范围为 `0..65535`
- `len=0` 写两个零字节
- body bytes 必须是合法 UTF-8

### 9.3 `bin`

- 固定写 `u16(len) + payload`, 长度使用小端
- `len` 范围为 `0..65535`
- `len=0` 写两个零字节
- `>65535` 非法

### 9.4 `list`

- `count=0` 只能写 `00`
- `1..255` 必须写 `01`
- `>255` 非法

### 9.5 `list<bool>`

- `list<bool>` 必须编码为 `count + bitset`
- 不允许再叠加 presence bitmap 或额外 body

### 9.6 `1-bit default-state` list

- `list<i8/u8/i16/u16/i32/u32/i64/u64/f32/f64/enum/struct>` 必须编码为 `count + value bitmap + non-default bodies`
- bitmap 中 bit=`0` 表示默认值元素, 不写 body
- bitmap 中 bit=`1` 表示非默认值元素, 按 schema 顺序写入 body
- 默认值元素不得写入 body
- 非默认值元素不得省略 body
- 该优化布局只用于非 nullable 元素
- `enum` 的默认值按 schema 第一个枚举项判断, 不是按数值 `0` 判断
- 如果 schema 第一项的数值不是 `0`, 则用户态 `0` 必须先归一化为该默认枚举值后再参与默认值判定与 bitmap 判定
- `struct` 的默认值按“所有字段都为默认值”判断
- `struct` 的非默认值元素 body 必须递归使用 struct 编码规则
- 非 nullable `list<struct>` 中的 `nil` / `null` / `undefined` 元素与“所有字段都为默认值”的元素在 wire 上等价, 都必须落到 bitmap=`0`

### 9.7 Nullable list 元素

对 `list<T | nil>`, 当 `T` 是标量、enum 或 struct 时, count 后写一个 nullable bitmap, 再按顺序写所有非 null 元素的完整 typed-value. bitmap 每个 list index 占 1 bit, `1` 表示 null. 即使非 null 值是默认值, 也必须写 typed-value, 以区别于 null. Padding bit 必须为 `0`.

当 `T` 是 `text`、`bin`、`list` 或 `map` 时, null 规范化为空值, 沿用对应空值编码, 不写 nullable bitmap.

### 9.8 `list<text>` / `list<bin>` 列表元素

- `list<text>` 每个元素固定写 `u16(len) + UTF-8 bytes`
- `list<bin>` 每个元素固定写 `u16(len) + payload`
- 空元素固定写两个零字节

### 9.9 Nullable map 值

对 `map<K, V | nil>`, 当 `V` 是标量、enum 或 struct 时, count 后先写 nullable value bitmap, 再按规范化 key 编码字节升序写 entries. bitmap 位置对应排序后的 entry 顺序, `1` 表示 null. Null value 不写 payload. 非 null value 使用完整 typed-value 编码, 默认值也必须写入. Padding bit 必须为 `0`.

当 `V` 是 `text`、`bin`、`list` 或 `map` 时, null 规范化为空值, 沿用对应空值编码, 不写 value bitmap. Map key 永远不可 nullable.

### 9.10 API 直接值

API 参数和返回值直接使用 nullable 标量、enum 或 struct 时, typed-value 前写一个 byte. 该 byte 的 MSB 为 null bit, 其余 bit 必须为 `0`. Null 时省略 typed-value. 非 null 时写完整 typed-value, 包括默认值. nullable `text`、`bin`、`list`、`map` 不写该 byte, 而是规范化为空值.

解码器可以对非规范编码直接报错.

nullable 类型在 schema 中通过 `| nil` 声明, 例如:

```sb
Profile {
    age u8 | nil
    status AccountStatus | nil
    manager Manager | nil
    scores list<u32 | nil>
    limits map<text, u32 | nil>
    labels map<text, text | nil>
}

profile.lookup(id u32 | nil) => u32 | nil
```

此例中的 struct 字段按 nullable bitmap 顺序记录 `age`、`status`、`manager` 是否为 null. `scores` 与 `limits` 在容器 body 中各自记录 null 元素/值 bitmap. `labels` 的 null 值按空文本编码, 不额外占 bitmap. API 参数与返回值按第 9.10 节编码.

## 10. `Game` 示例

Schema:

```sb
Game{
    id u32
    name text
}
```

字段 tag 宽度:

- `id`: `1 bit`
- `name`: `0 bit`, text 固定长度前缀不需要 tag

总共 `1 bit`, 所以 header 占 `1 byte`.

### 10.1 `Game{id:0, name:"lol"}`

逻辑 tag:

- `id = 0`

header 位流:

```text
0 | 0000000
```

按连续 bitstream 且 `MSB -> LSB` 填充后:

```text
00000000 = 0x00
```

body (按字段顺序):

- `name`: `03 00 6C 6F 6C`

最终 wire:

```text
00 03 00 6C 6F 6C
```

### 10.2 `Game{id:7, name:""}`

逻辑 tag:

- `id = 1`

header 位流:

```text
1 | 0000000
```

按连续 bitstream 且 `MSB -> LSB` 填充后:

```text
10000000 = 0x80
```

body (按字段顺序):

- `id`: `07 00 00 00`
- `name`: `00 00`

最终 wire:

```text
80 07 00 00 00 00 00
```

### 10.3 `Game{id:7, name:"lol"}`

逻辑 tag:

- `id = 1`

header 位流:

```text
1 | 0000000
```

按连续 bitstream 且 `MSB -> LSB` 填充后:

```text
10000000 = 0x80
```

body (按字段顺序):

- `id`: `07 00 00 00`
- `name`: `03 00 6C 6F 6C`

最终 wire:

```text
80 07 00 00 00 03 00 6C 6F 6C
```

### 10.4 混合字段与 list 示例

Schema:

```sb
Demo{
    id u32
    title text
    desc text
    blob bin
    items list<u32>
}
```

字段 tag 宽度:

- `id`: `1 bit`
- `items`: `2 bit`

`title`、`desc`、`blob` 不占 tag bits. 总共 `3 bit`, 所以 header 占 `1 byte`.

假设:

- `id = 7`，所以 `id = 1`
- `title = "a"`
- `desc` 长度为 `300` 字节
- `blob` 为空
- `items = [1, 2, 3]`，count 可用 `u8`，所以 `items = 01`

header 位流:

```text
1 | 01
```

把它当作连续 bitstream, 按 `MSB -> LSB` 填充后:

```text
10100000
  0xA0
```

body 按字段顺序写入:

- `id`: `07 00 00 00`
- `title`: `01 00 61`
- `desc`: `2C 01` 后接 300 个 `62` 字节
- `blob`: `00 00`
- `items`: `03 E0 01 00 00 00 02 00 00 00 03 00 00 00`

`items` 的 header tag 表示 list count 使用 `u8`. list body 中 `03` 是 count, `E0` 是三个非默认元素的 value bitmap.

## 11. 设计取舍

这版草案的核心取舍是:

- 用 header 中的默认值状态减少常见标量和 list body
- `text` / `bin` 采用统一的固定 `u16` 长度前缀, 不编码长度状态
- 保留顺序读取, 不引入 pointer
- 不为部分读取优化

它适合:

- 完整编解码
- 固定 schema
- 零值标量、小 list 和有固定 schema 的结构数据很常见

它不适合:

- 需要强兼容演进
- 需要随机访问
- 希望 runtime 规则尽量极简到只有“presence bit + 固定长度前缀”

## 12. 错误与规范化策略

当前协议采用**严格解码**策略, 不提供“尽量兼容”的规范模式.

### 12.1 非规范编码

以下情况统一视为解码错误:

- 默认值 list bitmap 将默认值元素标记为有 body
- 默认值 list bitmap 将非默认值元素标记为省略 body
- nullable list/map 的 null bitmap 与 value payload 不一致
- `list` / `map` 使用了非法状态值
- `text` / `bin` 长度或容器 count 超出类型允许的范围
- header、nullable bitmap、list bitmap 与 body 实际内容不一致

也就是:

- 解码器应拒绝所有 non-canonical encoding
- 不应在规范实现中自动“纠正”或“兼容”这些输入

### 12.2 错误信息

运行时错误信息建议至少包含以下字段:

- 路径
  - 例如 `Game.Name`
  - 或 `Games[3].Title`
- 阶段
  - `header`
  - `nullable_bitmap`
  - `value_bitmap`
  - `field_body`
- 偏移
  - `byte offset`
  - 如果发生在 bitstream 中, 再补 `bit offset`
- 状态
  - 当前读到的 `1 bit` / `2 bit` 状态值
- 长度信息
  - 实际 `len` / `count`
  - 以及对应的允许范围

错误文本不必强制完全一致, 但应能回答这几个问题:

- 出错的是哪个字段
- 出错发生在解码的哪一阶段
- 读到了什么状态或长度
- 为什么这在当前规则下非法

## 13. 回归样例

建议长期保留以下回归样例:

- `Game{id:0, name:"lol"} -> 00 03 00 6C 6F 6C`
- `Game{id:7, name:""} -> 80 07 00 00 00 00 00`
- `Game{id:7, name:"lol"} -> 80 07 00 00 00 03 00 6C 6F 6C`
- `Demo` 的混合字段与 list 编码示例
- `list<u32> = [1, 2, 0, 0, 3]` 位图示例
- `list<i8> = [1, 2, 0, 0, 3]` 位图示例
- `list<struct>` list 的 bitmap 语义示例
- Nullable struct、list 和 map 的 null/default bitmap 示例

还需要补边界测试:

- `u16` 长度边界 `0/1/255/256/65535/65536`
- `count=0/255/256`
- 非规范编码
- `-0.0` 被规范化为 `0.0`

当前仓库的实现落点、目录结构和测试入口见 [IMPLEMENTATION.md](IMPLEMENTATION.md). 这些内容不构成协议约束.

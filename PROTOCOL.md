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
- 变长字段放在尾部顺序编码, 不引入 pointer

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

说明:

- `f32/f64` 接受 `-0.0` 在编码时被视为零值并被规范化为 `0.0`
- Go 中 `nil slice` 与空 slice 在 wire 上等价
- `enum` 默认值按 schema 第一项判断; 如果第一项的数值不是 `0`, 则用户态传入的 `0` 在默认值判断、相等性判断和 list bitmap 判定时都要先归一化到该默认枚举值, 但 wire 上仍然只表现为“默认值 => tag/bitmap 为 0, 不写 body”
- `struct` 的 wire 只区分“零值 struct”与“非零 struct”; 对 struct 字段和 `list<struct>` 元素, Go 的 `nil` 指针与全默认字段 struct, 以及 TypeScript 的 `null` / `undefined` 与全默认对象, 在 wire 上都等价于零值 struct, 差异只存在于各语言的用户态表示

## 5. 总体布局

一个结构体编码为:

```text
header + body
```

其中:

- `header`: 逐字段写入 tag bit, 定长且可预先算出字节数
- `body`: 按 **schema 字段顺序** 依次写入每个字段的实际内容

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

tag 宽度 `2 bit`:

- `00 = 空串, 不传 body`
- `01 = 长度使用 u8`
- `10 = 长度使用 u16`
- `11 = 非法`

body 形式:

- `01`: `u8(len) + bytes`
- `10`: `u16(len) + bytes`

约束:

- `text` 的 body bytes 必须是合法 UTF-8
- 编码器必须拒绝无法表示为合法 UTF-8 的文本值
- 解码器遇到非法 UTF-8 bytes 必须直接报错

### 6.4 `bin`

tag 宽度 `2 bit`:

- `00 = 空, 不传 body`
- `01 = 长度使用 u8`
- `10 = 长度使用 u16`
- `11 = 长度使用 u24`

body 形式:

- `01`: `u8(len) + bytes`
- `10`: `u16(len) + bytes`
- `11`: `u24(len) + bytes`

约束:

- 单个 `bin` 字段最大长度为 `16777215` (`0xFFFFFF`)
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

map key 仅允许 `bool`、有符号或无符号整数、`text` 与声明的 enum. 值可为任意可序列化基础类型、enum、struct、`list<T>` 或 `map<K, V>`, 也可继续递归嵌套. `nil` 不是值类型. 容器不能隐藏 struct 引用环.

输出前按 key 的规范化编码字节做升序字典序排列. enum key 先执行与普通 enum 相同的归一化和可赋值性检查. 若不同内存 key 归一化后产生相同 key 字节, 编码失败. 解码器拒绝重复 wire key, 但允许输入项未排序.

key 使用直接 typed-value 编码: bool 为一个字节, 整数为定宽小端, enum 为一个字节, text 使用现有紧凑 text 状态与 payload. 值使用现有直接 typed-value 编码, 并递归扩展 list/map.

### 6.7 `struct`

嵌套 `struct` 使用 `1 bit`:

- `0 = 零值 struct, 不传 body`
- `1 = 递归编码整个子 struct`

说明:

- 这里的“零值 struct”按语义判断, 不是按用户态表示判断
- 因此 `nil` / `null` / `undefined` 与“所有字段都为默认值”的 struct 在 wire 上必须编码成同一个 `0` 状态

### 6.8 递归类型与既有 list 编码

`.sb` 类型表达式采用 `Type := NamedType | list<Type> | map<MapKeyType, Type>`. `list<T>` 与 `map<K, V>` 可递归嵌套. 既有非嵌套 list 元素类型继续使用原优化布局, 保持已有 list wire bytes 不变. 当 list 元素本身是 list 或 map 时, 每个元素使用递归 typed-value 编码.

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
- `list` 的 `item header block` 也复用这一套 bit 打包规则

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
- `list<text>`: count 后跟“元素状态头 + 元素数据尾部”
- `list<bin>`: count 后跟“元素状态头 + 元素数据尾部”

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

其中 `list<text>` / `list<bin>` 的列表内布局为:

```text
count + item header block + item tail
```

- `item header block`: 每个元素占 `2 bit`
- `item tail`: 按元素顺序写入所有非空元素的数据

`list<text>` 的元素状态:

- `00 = 空串`
- `01 = 长度使用 u8`
- `10 = 长度使用 u16`
- `11 = 非法`

`list<bin>` 的元素状态:

- `00 = 空`
- `01 = 长度使用 u8`
- `10 = 长度使用 u16`
- `11 = 长度使用 u24`

说明:

- 列表内的 `text` / `bin` 元素与字段级 `text` / `bin` 使用同一套紧凑长度语义
- `item_header_size = ceil(count * 2 / 8)`
- 空元素只在 `item header block` 中占状态位, 不在 `item tail` 中占 body
- `item header block` 也按“连续 bitstream + MSB -> LSB”打包
- 由于 `item header block` 总是从 `count` 之后的字节边界开始, 且每个元素固定占 `2 bit`, 所以**单个元素状态不会跨字节**
- 每 `4` 个元素正好占满 `1` 个字节; 超过 `4` 个元素时, 是整个 `item header block` 跨到下一个字节, 不是某个元素状态被拆开

## 9. 规范编码要求

必须使用最短合法编码.

### 9.1 定宽字段

- 默认值必须写 tag=`0`
- 非默认值必须写 tag=`1` 并在 body 传实际值

### 9.2 `text`

- `len=0` 只能写 `00`
- `1..255` 必须写 `01`
- `256..65535` 必须写 `10`
- body bytes 必须是合法 UTF-8

### 9.3 `bin`

- `len=0` 只能写 `00`
- `1..255` 必须写 `01`
- `256..65535` 必须写 `10`
- `65536..16777215` 必须写 `11`
- `>16777215` 非法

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
- `enum` 的默认值按 schema 第一个枚举项判断, 不是按数值 `0` 判断
- 如果 schema 第一项的数值不是 `0`, 则用户态 `0` 必须先归一化为该默认枚举值后再参与默认值判定与 bitmap 判定
- `struct` 的默认值按“所有字段都为默认值”判断
- `struct` 的非默认值元素 body 必须递归使用 struct 编码规则
- `list<struct>` 中的 `nil` / `null` / `undefined` 元素与“所有字段都为默认值”的元素在 wire 上等价, 都必须落到 bitmap=`0`

### 9.7 `list<text>` / `list<bin>` 列表元素

- `list<text>` 列表中的空字符串元素必须写 `00`
- `list<text>` 列表中的非空元素必须按 `u8/u16` 最短长度编码
- `list<bin>` 列表中的空元素必须写 `00`
- `list<bin>` 列表中的非空元素必须按 `u8/u16/u24` 最短长度编码

解码器可以对非规范编码直接报错.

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
- `name`: `2 bit`

总共 `3 bit`, 所以 header 占 `1 byte`.

### 10.1 `Game{id:0, name:"lol"}`

逻辑 tag:

- `id = 0`
- `name = 01`

header 位流:

```text
0 | 01 | 00000
```

按连续 bitstream 且 `MSB -> LSB` 填充后:

```text
00100000 = 0x20
```

body (按字段顺序, 只有 `name` 非零):

- `name`: `03 6C 6F 6C`

最终 wire:

```text
20 03 6C 6F 6C
```

### 10.2 `Game{id:7, name:""}`

逻辑 tag:

- `id = 1`
- `name = 00`

header 位流:

```text
1 | 00 | 00000
```

按连续 bitstream 且 `MSB -> LSB` 填充后:

```text
10000000 = 0x80
```

body (按字段顺序, 只有 `id` 非零):

- `id`: `07 00 00 00`

最终 wire:

```text
80 07 00 00 00
```

### 10.3 `Game{id:7, name:"lol"}`

逻辑 tag:

- `id = 1`
- `name = 01`

header 位流:

```text
1 | 01 | 00000
```

按连续 bitstream 且 `MSB -> LSB` 填充后:

```text
10100000 = 0xA0
```

body (按字段顺序):

- `id`: `07 00 00 00`
- `name`: `03 6C 6F 6C`

最终 wire:

```text
A0 07 00 00 00 03 6C 6F 6C
```

### 10.4 跨字节 header 示例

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
- `title`: `2 bit`
- `desc`: `2 bit`
- `blob`: `2 bit`
- `items`: `2 bit`

总共 `9 bit`, 所以 header 占 `2 byte`.

假设:

- `id = 7`，所以 `id = 1`
- `title = "a"`，长度可用 `u8`，所以 `title = 01`
- `desc` 长度为 `300`，需用 `u16`，所以 `desc = 10`
- `blob` 为空，所以 `blob = 00`
- `items = [1, 2, 3]`，count 可用 `u8`，所以 `items = 01`

header 位流:

```text
1 | 01 | 10 | 00 | 01
```

把它当作连续 bitstream, 按 `MSB -> LSB` 填充后:

```text
10110000 10000000
   0xB0     0x80
```

这里最后一个字段 `items = 01` 正好跨字节:

- `items` 的第 1 个 bit(`0`) 落在第 1 个字节的 bit0
- `items` 的第 2 个 bit(`1`) 落在第 2 个字节的 bit7

这就是“允许 2-bit tag 跨字节”的具体效果.

### 10.5 `list<text>` / `list<bin>` 列表的 `item header block` 示例

对于 `list<text>` / `list<bin>` 列表, `item header block` 虽然也是 bitstream, 但因为它从 `count` 之后的字节边界开始, 且每个元素状态固定占 `2 bit`, 所以**单个元素状态不会跨字节**.

假设:

- 有一个 `list<text>` 列表, `count = 5`
- 5 个元素状态依次为: `01 | 00 | 10 | 01 | 00`

那么前 `4` 个元素正好占满第 `1` 个字节:

```text
01 | 00 | 10 | 01
= 01001001
= 0x49
```

第 `5` 个元素从下一个字节重新开始:

```text
00 | 000000
= 00000000
= 0x00
```

因此 `item header block` 是:

```text
49 00
```

这里跨字节的是整个 `item header block`, 不是某个单独元素状态.

## 11. 设计取舍

这版草案的核心取舍是:

- 用更复杂的 header 换更小的零值/短字符串包体
- 保留顺序读取, 不引入 pointer
- 不为部分读取优化

它适合:

- 完整编解码
- 固定 schema
- 短 `text` / 短 `bin` / 小 list 很常见

它不适合:

- 需要强兼容演进
- 需要随机访问
- 希望 runtime 规则尽量极简到只有“presence bit + 固定长度前缀”

## 12. 错误与规范化策略

当前协议采用**严格解码**策略, 不提供“尽量兼容”的规范模式.

### 12.1 非规范编码

以下情况统一视为解码错误:

- 本应使用更短编码, 却使用了更长编码
- 默认值元素仍然写入了 body
- 非默认值元素缺少 body
- `text` / `bin` / `list` 使用了非法状态值
- 长度或 count 超出该状态允许的范围
- header、bitmap、item header block 与 body 实际内容不一致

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
  - `fixed_block`
  - `var_tail`
  - `value_bitmap`
  - `item_header_block`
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

- `Game{id:0, name:"lol"} -> 20 03 6C 6F 6C`
- `Game{id:7, name:""} -> 80 07 00 00 00`
- `Game{id:7, name:"lol"} -> A0 07 00 00 00 03 6C 6F 6C`
- `Demo` 的跨字节 header 示例
- `list<text>` / `list<bin>` 的 `item header block = 49 00` 示例
- `list<u32> = [1, 2, 0, 0, 3]` 位图示例
- `list<i8> = [1, 2, 0, 0, 3]` 位图示例
- `list<struct>` list 的 bitmap 语义示例

还需要补边界测试:

- `u8/u16/u24` 长度边界
- `count=0/255/256`
- 非规范编码
- `-0.0` 被规范化为 `0.0`

当前仓库的实现落点、目录结构和测试入口见 [IMPLEMENTATION.md](IMPLEMENTATION.md). 这些内容不构成协议约束.

package sb

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"unicode/utf8"
)

const (
	StateZero uint8 = 0
	StateU8   uint8 = 1
	StateU16  uint8 = 2
	StateU24  uint8 = 3
)

func HeaderSize(bitCount int) int {
	if bitCount <= 0 {
		return 0
	}
	return (bitCount + 7) / 8
}

func headerBitCount(widths []uint8) (int, error) {
	bitCount := 0
	for i, width := range widths {
		if width > 2 {
			return 0, fmt.Errorf("header field[%d] invalid width: %d", i, width)
		}
		bitCount += int(width)
	}
	return bitCount, nil
}

func ReadHeader(data []byte, widths []uint8, out []uint8, kind string) error {
	if len(widths) != len(out) {
		return fmt.Errorf("%s widths/out length mismatch: %d != %d", kind, len(widths), len(out))
	}
	bitCount, err := headerBitCount(widths)
	if err != nil {
		return fmt.Errorf("%s: %w", kind, err)
	}
	headerSize := HeaderSize(bitCount)
	if len(data) != headerSize {
		return fmt.Errorf("%s invalid header size: %d != %d", kind, len(data), headerSize)
	}
	if err := ValidatePaddingZero(data, bitCount, kind); err != nil {
		return err
	}
	reader := NewBitReader(data, bitCount)
	for i, width := range widths {
		if width == 0 {
			out[i] = 0
			continue
		}
		value, err := reader.ReadBits(int(width))
		if err != nil {
			return fmt.Errorf("%s field[%d]: %w", kind, i, err)
		}
		out[i] = value
	}
	return nil
}

func WriteHeader(dst []byte, widths []uint8, values []uint8) error {
	if len(widths) != len(values) {
		return fmt.Errorf("header widths/values length mismatch: %d != %d", len(widths), len(values))
	}
	bitCount, err := headerBitCount(widths)
	if err != nil {
		return err
	}
	headerSize := HeaderSize(bitCount)
	if len(dst) != headerSize {
		return fmt.Errorf("header dst invalid size: %d != %d", len(dst), headerSize)
	}
	for i := range dst {
		dst[i] = 0
	}
	bitOffset := 0
	for i, width := range widths {
		value := values[i]
		if width == 0 {
			if value != 0 {
				return fmt.Errorf("header field[%d] has value %d for zero width", i, value)
			}
			continue
		}
		maxValue := uint8(0xFF)
		if width < 8 {
			maxValue = (1 << width) - 1
		}
		if value > maxValue {
			return fmt.Errorf("header field[%d] value %d exceeds %d-bit max %d", i, value, width, maxValue)
		}
		for shift := int(width) - 1; shift >= 0; shift-- {
			if (value>>shift)&1 == 1 {
				byteIndex := bitOffset / 8
				bitIndex := 7 - (bitOffset % 8)
				dst[byteIndex] |= 1 << bitIndex
			}
			bitOffset++
		}
	}
	return nil
}

func bitmapSize(count int) int {
	if count <= 0 {
		return 0
	}
	return (count + 7) / 8
}

func itemHeaderSize(count int) int {
	if count <= 0 {
		return 0
	}
	return (count*2 + 7) / 8
}

type BitReader struct {
	data      []byte
	bitLimit  int
	bitOffset int
}

type EnumMeta[T ~uint8] struct {
	Default      T
	Valid        []T
	ZeroIsMember bool
}

func DefineEnum[T ~uint8](defaultValue T, valid ...T) EnumMeta[T] {
	zeroIsMember := false
	for _, item := range valid {
		if item == 0 {
			zeroIsMember = true
			break
		}
	}
	return EnumMeta[T]{
		Default:      defaultValue,
		Valid:        valid,
		ZeroIsMember: zeroIsMember,
	}
}

func IsEnum[T ~uint8](meta EnumMeta[T], value T) bool {
	for _, item := range meta.Valid {
		if item == value {
			return true
		}
	}
	return false
}

func NormalizeEnum[T ~uint8](meta EnumMeta[T], value T) T {
	if IsEnum(meta, value) {
		return value
	}
	if value == 0 {
		return meta.Default
	}
	return value
}

func IsDefaultEnum[T ~uint8](meta EnumMeta[T], value T) bool {
	return NormalizeEnum(meta, value) == meta.Default
}

func IsAssignableEnum[T ~uint8](meta EnumMeta[T], value T) bool {
	return IsEnum(meta, value) || (value == 0 && !meta.ZeroIsMember)
}

func EqEnumValue[T ~uint8](meta EnumMeta[T], left, right T) bool {
	return NormalizeEnum(meta, left) == NormalizeEnum(meta, right)
}

func EqEnumList[T ~uint8](meta EnumMeta[T], left, right []T) bool {
	return slices.EqualFunc(left, right, func(a, b T) bool { return EqEnumValue(meta, a, b) })
}

func getEnumListItem[T ~uint8](meta EnumMeta[T], buf *bytes.Buffer) (T, error) {
	value, err := GetU8(buf)
	if err != nil {
		return 0, err
	}
	item := T(value)
	if !IsEnum(meta, item) {
		return 0, fmt.Errorf("非法枚举值: %d", item)
	}
	return item, nil
}

func setEnumListItem[T ~uint8](meta EnumMeta[T], buf *bytes.Buffer, item T) error {
	if !IsEnum(meta, item) {
		return fmt.Errorf("非法枚举值: %d", item)
	}
	return SetU8(buf, uint8(item))
}

func sizeEnumListItem[T ~uint8](meta EnumMeta[T], item T) (int, error) {
	if !IsAssignableEnum(meta, item) {
		return 0, fmt.Errorf("非法枚举值: %d", item)
	}
	return 1, nil
}

func GetEnumListInto[T ~uint8](meta EnumMeta[T], buf *bytes.Buffer, state uint8, dst []T) ([]T, error) {
	return GetDefaultListInto(
		buf,
		state,
		dst,
		func() T { return meta.Default },
		func(next *bytes.Buffer) (T, error) { return getEnumListItem(meta, next) },
	)
}

func SetEnumList[T ~uint8](meta EnumMeta[T], buf *bytes.Buffer, state uint8, values []T) error {
	return SetDefaultList(
		buf,
		state,
		values,
		func(item T) bool { return IsDefaultEnum(meta, item) },
		func(item T) (int, error) { return sizeEnumListItem(meta, item) },
		func(next *bytes.Buffer, item T) error { return setEnumListItem(meta, next, item) },
	)
}

func SizeEnumList[T ~uint8](meta EnumMeta[T], values []T) (int, error) {
	return SizeDefaultList(
		values,
		func(item T) bool { return IsDefaultEnum(meta, item) },
		func(item T) (int, error) { return sizeEnumListItem(meta, item) },
	)
}

type StructField[T any] struct {
	Label    string
	IsZero   func(*T) bool
	Validate func(*T) error
	Equal    func(*T, *T) bool
}

func NullableField[T any, V any](label string, get func(*T) V, isNil func(V) bool, isDefault func(V) bool, validate func(V) error, equal func(V, V) bool) StructField[T] {
	return StructField[T]{
		Label:  label,
		IsZero: func(value *T) bool { current := get(value); return !isNil(current) && isDefault(current) },
		Validate: func(value *T) error {
			current := get(value)
			if isNil(current) {
				return nil
			}
			return validate(current)
		},
		Equal: func(left, right *T) bool {
			leftValue, rightValue := get(left), get(right)
			leftNil, rightNil := isNil(leftValue), isNil(rightValue)
			if leftNil || rightNil {
				return leftNil && rightNil
			}
			return equal(leftValue, rightValue)
		},
	}
}

type StructMeta[T any] struct {
	Fields []StructField[T]
}

func DefineStruct[T any](fields ...StructField[T]) StructMeta[T] {
	return StructMeta[T]{Fields: fields}
}

func IsZeroStruct[T any](meta StructMeta[T], value *T) bool {
	if value == nil {
		return true
	}
	for _, field := range meta.Fields {
		if !field.IsZero(value) {
			return false
		}
	}
	return true
}

func ValidateStruct[T any](meta StructMeta[T], value *T) error {
	if value == nil {
		return nil
	}
	for _, field := range meta.Fields {
		if err := field.Validate(value); err != nil {
			return fmt.Errorf("%s: %w", field.Label, err)
		}
	}
	return nil
}

func EqStruct[T any](meta StructMeta[T], left, right *T) bool {
	if IsZeroStruct(meta, left) && IsZeroStruct(meta, right) {
		return true
	}
	if left == nil || right == nil {
		return false
	}
	for _, field := range meta.Fields {
		if !field.Equal(left, right) {
			return false
		}
	}
	return true
}

func ScalarField[T any, V comparable](label string, get func(*T) V) StructField[T] {
	var zero V
	return StructField[T]{
		Label:    label,
		IsZero:   func(value *T) bool { return get(value) == zero },
		Validate: func(*T) error { return nil },
		Equal:    func(left, right *T) bool { return get(left) == get(right) },
	}
}

func EnumField[T any, V ~uint8](label string, get func(*T) V, isAssignable func(V) bool, isDefault func(V) bool, equal func(V, V) bool) StructField[T] {
	return StructField[T]{
		Label:  label,
		IsZero: func(value *T) bool { return isDefault(get(value)) },
		Validate: func(value *T) error {
			item := get(value)
			if !isAssignable(item) {
				return fmt.Errorf("非法枚举值: %d", item)
			}
			return nil
		},
		Equal: func(left, right *T) bool { return equal(get(left), get(right)) },
	}
}

func TextField[T any](label string, get func(*T) string) StructField[T] {
	return StructField[T]{
		Label:  label,
		IsZero: func(value *T) bool { return get(value) == "" },
		Validate: func(value *T) error {
			_, err := SizeText(get(value))
			return err
		},
		Equal: func(left, right *T) bool { return get(left) == get(right) },
	}
}

func BinField[T any](label string, get func(*T) []byte) StructField[T] {
	return StructField[T]{
		Label:  label,
		IsZero: func(value *T) bool { return len(get(value)) == 0 },
		Validate: func(value *T) error {
			_, err := SizeBin(get(value))
			return err
		},
		Equal: func(left, right *T) bool { return bytes.Equal(get(left), get(right)) },
	}
}

func SliceField[T any, V any](label string, get func(*T) []V, validate func([]V) error, equal func([]V, []V) bool) StructField[T] {
	return StructField[T]{
		Label:    label,
		IsZero:   func(value *T) bool { return len(get(value)) == 0 },
		Validate: func(value *T) error { return validate(get(value)) },
		Equal:    func(left, right *T) bool { return equal(get(left), get(right)) },
	}
}

func MapField[T any, K comparable, V any](label string, get func(*T) map[K]V, validate func(map[K]V) error, equal func(map[K]V, map[K]V) bool) StructField[T] {
	return StructField[T]{
		Label:    label,
		IsZero:   func(value *T) bool { return len(get(value)) == 0 },
		Validate: func(value *T) error { return validate(get(value)) },
		Equal:    func(left, right *T) bool { return equal(get(left), get(right)) },
	}
}

func PtrField[T any, V any](label string, get func(*T) *V, validate func(*V) error, isZero func(*V) bool, equal func(*V, *V) bool) StructField[T] {
	return StructField[T]{
		Label:    label,
		IsZero:   func(value *T) bool { return isZero(get(value)) },
		Validate: func(value *T) error { return validate(get(value)) },
		Equal:    func(left, right *T) bool { return equal(get(left), get(right)) },
	}
}

func NewBitReader(data []byte, bitLimit int) *BitReader {
	maxBits := len(data) * 8
	if bitLimit < 0 || bitLimit > maxBits {
		bitLimit = maxBits
	}
	return &BitReader{data: data, bitLimit: bitLimit}
}

func (r *BitReader) ReadBit() (bool, error) {
	if r.bitOffset >= r.bitLimit {
		return false, fmt.Errorf("not enough bits")
	}
	byteIndex := r.bitOffset / 8
	bitIndex := 7 - (r.bitOffset % 8)
	r.bitOffset++
	return (r.data[byteIndex] & (1 << bitIndex)) != 0, nil
}

func (r *BitReader) ReadBits(width int) (uint8, error) {
	if width <= 0 || width > 8 {
		return 0, fmt.Errorf("invalid bit width: %d", width)
	}
	var value uint8
	for i := 0; i < width; i++ {
		bit, err := r.ReadBit()
		if err != nil {
			return 0, err
		}
		value <<= 1
		if bit {
			value |= 1
		}
	}
	return value, nil
}

func ValidatePaddingZero(data []byte, usedBits int, kind string) error {
	maxBits := len(data) * 8
	if usedBits < 0 || usedBits > maxBits {
		return fmt.Errorf("%s invalid used bits: %d not in [0,%d]", kind, usedBits, maxBits)
	}
	for bitOffset := usedBits; bitOffset < len(data)*8; bitOffset++ {
		byteIndex := bitOffset / 8
		bitIndex := 7 - (bitOffset % 8)
		if (data[byteIndex] & (1 << bitIndex)) != 0 {
			return fmt.Errorf("%s padding bit %d is not zero", kind, bitOffset-usedBits)
		}
	}
	return nil
}

func GetU8(buf *bytes.Buffer) (uint8, error) {
	if buf.Len() < 1 {
		return 0, fmt.Errorf("not enough data")
	}
	return buf.Next(1)[0], nil
}

func SetU8(buf *bytes.Buffer, value uint8) error {
	return buf.WriteByte(value)
}

func GetI8(buf *bytes.Buffer) (int8, error) {
	value, err := GetU8(buf)
	return int8(value), err
}

func SetI8(buf *bytes.Buffer, value int8) error {
	return SetU8(buf, uint8(value))
}

func GetU16(buf *bytes.Buffer) (uint16, error) {
	if buf.Len() < 2 {
		return 0, fmt.Errorf("not enough data")
	}
	data := buf.Next(2)
	return uint16(data[0]) | uint16(data[1])<<8, nil
}

func SetU16(buf *bytes.Buffer, value uint16) error {
	_, err := buf.Write([]byte{byte(value), byte(value >> 8)})
	return err
}

func GetI16(buf *bytes.Buffer) (int16, error) {
	value, err := GetU16(buf)
	return int16(value), err
}

func SetI16(buf *bytes.Buffer, value int16) error {
	return SetU16(buf, uint16(value))
}

func GetU24(buf *bytes.Buffer) (uint32, error) {
	if buf.Len() < 3 {
		return 0, fmt.Errorf("not enough data")
	}
	data := buf.Next(3)
	return uint32(data[0]) | uint32(data[1])<<8 | uint32(data[2])<<16, nil
}

func SetU24(buf *bytes.Buffer, value uint32) error {
	if value > 0xFFFFFF {
		return fmt.Errorf("u24 out of range: %d", value)
	}
	_, err := buf.Write([]byte{byte(value), byte(value >> 8), byte(value >> 16)})
	return err
}

func GetU32(buf *bytes.Buffer) (uint32, error) {
	if buf.Len() < 4 {
		return 0, fmt.Errorf("not enough data")
	}
	data := buf.Next(4)
	return uint32(data[0]) |
		uint32(data[1])<<8 |
		uint32(data[2])<<16 |
		uint32(data[3])<<24, nil
}

func SetU32(buf *bytes.Buffer, value uint32) error {
	_, err := buf.Write([]byte{byte(value), byte(value >> 8), byte(value >> 16), byte(value >> 24)})
	return err
}

func GetI32(buf *bytes.Buffer) (int32, error) {
	value, err := GetU32(buf)
	return int32(value), err
}

func SetI32(buf *bytes.Buffer, value int32) error {
	return SetU32(buf, uint32(value))
}

func GetU64(buf *bytes.Buffer) (uint64, error) {
	if buf.Len() < 8 {
		return 0, fmt.Errorf("not enough data")
	}
	data := buf.Next(8)
	return uint64(data[0]) |
		uint64(data[1])<<8 |
		uint64(data[2])<<16 |
		uint64(data[3])<<24 |
		uint64(data[4])<<32 |
		uint64(data[5])<<40 |
		uint64(data[6])<<48 |
		uint64(data[7])<<56, nil
}

func SetU64(buf *bytes.Buffer, value uint64) error {
	_, err := buf.Write([]byte{
		byte(value),
		byte(value >> 8),
		byte(value >> 16),
		byte(value >> 24),
		byte(value >> 32),
		byte(value >> 40),
		byte(value >> 48),
		byte(value >> 56),
	})
	return err
}

func GetI64(buf *bytes.Buffer) (int64, error) {
	value, err := GetU64(buf)
	return int64(value), err
}

func SetI64(buf *bytes.Buffer, value int64) error {
	return SetU64(buf, uint64(value))
}

func GetF32(buf *bytes.Buffer) (float32, error) {
	value, err := GetU32(buf)
	if err != nil {
		return 0, err
	}
	return math.Float32frombits(value), nil
}

func SetF32(buf *bytes.Buffer, value float32) error {
	return SetU32(buf, math.Float32bits(value))
}

func GetF64(buf *bytes.Buffer) (float64, error) {
	value, err := GetU64(buf)
	if err != nil {
		return 0, err
	}
	return math.Float64frombits(value), nil
}

func SetF64(buf *bytes.Buffer, value float64) error {
	return SetU64(buf, math.Float64bits(value))
}

func ListCountState(count int) (uint8, error) {
	if count < 0 {
		return 0, fmt.Errorf("negative list count: %d", count)
	}
	if count == 0 {
		return StateZero, nil
	}
	if count <= 0xFF {
		return StateU8, nil
	}
	return 0, fmt.Errorf("list count exceeds u8 max: %d", count)
}

func GetText(buf *bytes.Buffer) (string, error) {
	length, err := GetU16(buf)
	if err != nil {
		return "", err
	}
	if length == 0 {
		return "", nil
	}
	if buf.Len() < int(length) {
		return "", fmt.Errorf("text body not enough data: %d - %d", buf.Len(), length)
	}
	data := buf.Next(int(length))
	if !utf8.Valid(data) {
		return "", fmt.Errorf("text body invalid utf-8")
	}
	return string(data), nil
}

func SetText(buf *bytes.Buffer, value string) error {
	if !utf8.ValidString(value) {
		return fmt.Errorf("text value invalid utf-8")
	}
	if len(value) > 0xFFFF {
		return fmt.Errorf("text length exceeds u16 max: %d", len(value))
	}
	if err := SetU16(buf, uint16(len(value))); err != nil {
		return err
	}
	_, err := buf.WriteString(value)
	return err
}

func SizeText(value string) (int, error) {
	if !utf8.ValidString(value) {
		return 0, fmt.Errorf("text value invalid utf-8")
	}
	if len(value) > 0xFFFF {
		return 0, fmt.Errorf("text length exceeds u16 max: %d", len(value))
	}
	return 2 + len(value), nil
}

func GetBoolListInto(buf *bytes.Buffer, state uint8, dst []bool) ([]bool, error) {
	count, err := getListCount(buf, state)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		if dst != nil {
			return dst[:0], nil
		}
		return nil, nil
	}
	bitmap, err := readBitmap(buf, count, "bool list bitmap")
	if err != nil {
		return nil, err
	}
	if cap(dst) >= count {
		dst = dst[:count]
	} else {
		dst = make([]bool, count)
	}
	for i := 0; i < count; i++ {
		dst[i] = bitmapBit(bitmap, i)
	}
	return dst, nil
}

func SetBoolList(buf *bytes.Buffer, state uint8, values []bool) error {
	canonical, err := ListCountState(len(values))
	if err != nil {
		return err
	}
	if state != canonical {
		return fmt.Errorf("bool list state %d is not canonical for count %d", state, len(values))
	}
	if err := setListCount(buf, state, len(values)); err != nil {
		return err
	}
	if len(values) == 0 {
		return nil
	}
	bitmap := make([]byte, bitmapSize(len(values)))
	for i, value := range values {
		if !value {
			continue
		}
		byteIndex := i / 8
		bitIndex := 7 - (i % 8)
		bitmap[byteIndex] |= 1 << bitIndex
	}
	_, err = buf.Write(bitmap)
	return err
}

func SizeBoolList(values []bool) (int, error) {
	state, err := ListCountState(len(values))
	if err != nil {
		return 0, err
	}
	if state == StateZero {
		return 0, nil
	}
	return 1 + bitmapSize(len(values)), nil
}

func GetBinInto(buf *bytes.Buffer, dst []byte) ([]byte, error) {
	length, err := GetU16(buf)
	if err != nil {
		return nil, err
	}
	if length == 0 {
		if dst != nil {
			return dst[:0], nil
		}
		return nil, nil
	}
	if buf.Len() < int(length) {
		return nil, fmt.Errorf("bin body not enough data: %d - %d", buf.Len(), length)
	}
	if cap(dst) >= int(length) {
		dst = dst[:int(length)]
	} else {
		dst = make([]byte, int(length))
	}
	copy(dst, buf.Next(int(length)))
	return dst, nil
}

func GetBin(buf *bytes.Buffer) ([]byte, error) { return GetBinInto(buf, nil) }

func SetBin(buf *bytes.Buffer, value []byte) error {
	if len(value) > 0xFFFF {
		return fmt.Errorf("bin length exceeds u16 max: %d", len(value))
	}
	if err := SetU16(buf, uint16(len(value))); err != nil {
		return err
	}
	_, err := buf.Write(value)
	return err
}

func SizeBin(value []byte) (int, error) {
	if len(value) > 0xFFFF {
		return 0, fmt.Errorf("bin length exceeds u16 max: %d", len(value))
	}
	return 2 + len(value), nil
}

func GetBinListInto(buf *bytes.Buffer, state uint8, dst [][]byte) ([][]byte, error) {
	count, err := getListCount(buf, state)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		if dst != nil {
			return dst[:0], nil
		}
		return nil, nil
	}
	if cap(dst) >= count {
		dst = dst[:count]
	} else {
		dst = make([][]byte, count)
	}
	for i := range dst {
		item, itemErr := GetBinInto(buf, dst[i])
		if itemErr != nil {
			return nil, fmt.Errorf("bin list[%d]: %w", i, itemErr)
		}
		dst[i] = item
	}
	return dst, nil
}

func SetBinList(buf *bytes.Buffer, state uint8, values [][]byte) error {
	canonical, err := ListCountState(len(values))
	if err != nil {
		return err
	}
	if state != canonical {
		return fmt.Errorf("bin list state %d is not canonical for count %d", state, len(values))
	}
	if err := setListCount(buf, state, len(values)); err != nil {
		return err
	}
	for i, item := range values {
		if err := SetBin(buf, item); err != nil {
			return fmt.Errorf("bin list[%d]: %w", i, err)
		}
	}
	return nil
}

func SizeBinList(values [][]byte) (int, error) {
	state, err := ListCountState(len(values))
	if err != nil {
		return 0, err
	}
	if state == StateZero {
		return 0, nil
	}
	size := 1
	for i, item := range values {
		itemSize, itemErr := SizeBin(item)
		if itemErr != nil {
			return 0, fmt.Errorf("bin list[%d]: %w", i, itemErr)
		}
		size += itemSize
	}
	return size, nil
}

func getListCount(buf *bytes.Buffer, state uint8) (int, error) {
	switch state {
	case StateZero:
		return 0, nil
	case StateU8:
		value, err := GetU8(buf)
		if err != nil {
			return 0, err
		}
		if value == 0 {
			return 0, fmt.Errorf("list count state %d encoded zero count", state)
		}
		return int(value), nil
	case StateU16, StateU24:
		return 0, fmt.Errorf("list count state %d is illegal", state)
	default:
		return 0, fmt.Errorf("invalid list count state: %d", state)
	}
}

func setListCount(buf *bytes.Buffer, state uint8, count int) error {
	canonical, err := ListCountState(count)
	if err != nil {
		return err
	}
	if state != canonical {
		return fmt.Errorf("list count state %d is not canonical for count %d", state, count)
	}
	switch state {
	case StateZero:
		return nil
	case StateU8:
		return SetU8(buf, uint8(count))
	default:
		return fmt.Errorf("invalid list count state: %d", state)
	}
}

func readBitmap(buf *bytes.Buffer, count int, kind string) ([]byte, error) {
	size := bitmapSize(count)
	if buf.Len() < size {
		return nil, fmt.Errorf("%s not enough data: %d - %d", kind, buf.Len(), size)
	}
	data := append([]byte(nil), buf.Next(size)...)
	if err := ValidatePaddingZero(data, count, "bitmap"); err != nil {
		return nil, err
	}
	return data, nil
}

func bitmapBit(bitmap []byte, index int) bool {
	byteIndex := index / 8
	bitIndex := 7 - (index % 8)
	return (bitmap[byteIndex] & (1 << bitIndex)) != 0
}

func writeBitmapFromDefaults[T any](values []T, isDefault func(T) bool) ([]byte, int) {
	bitmap := make([]byte, bitmapSize(len(values)))
	nonDefaultCount := 0
	for i, item := range values {
		if isDefault(item) {
			continue
		}
		byteIndex := i / 8
		bitIndex := 7 - (i % 8)
		bitmap[byteIndex] |= 1 << bitIndex
		nonDefaultCount++
	}
	return bitmap, nonDefaultCount
}

func GetDefaultListInto[T any](buf *bytes.Buffer, state uint8, dst []T, defaultItem func() T, getItem func(*bytes.Buffer) (T, error)) ([]T, error) {
	count, err := getListCount(buf, state)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		if dst != nil {
			return dst[:0], nil
		}
		return nil, nil
	}
	bitmap, err := readBitmap(buf, count, "bitmap list")
	if err != nil {
		return nil, err
	}
	if cap(dst) >= count {
		dst = dst[:count]
	} else {
		dst = make([]T, count)
	}
	for i := 0; i < count; i++ {
		if !bitmapBit(bitmap, i) {
			dst[i] = defaultItem()
			continue
		}
		item, itemErr := getItem(buf)
		if itemErr != nil {
			return nil, fmt.Errorf("bitmap list[%d]: %w", i, itemErr)
		}
		dst[i] = item
	}
	return dst, nil
}

func SetDefaultList[T any](buf *bytes.Buffer, state uint8, values []T, isDefault func(T) bool, sizeItem func(T) (int, error), setItem func(*bytes.Buffer, T) error) error {
	canonical, err := ListCountState(len(values))
	if err != nil {
		return err
	}
	if state != canonical {
		return fmt.Errorf("bitmap list state %d is not canonical for count %d", state, len(values))
	}
	if err := setListCount(buf, state, len(values)); err != nil {
		return err
	}
	if len(values) == 0 {
		return nil
	}
	bitmap, _ := writeBitmapFromDefaults(values, isDefault)
	if _, err := buf.Write(bitmap); err != nil {
		return err
	}
	for i, item := range values {
		if isDefault(item) {
			continue
		}
		if _, err := sizeItem(item); err != nil {
			return fmt.Errorf("bitmap list[%d]: %w", i, err)
		}
		if err := setItem(buf, item); err != nil {
			return fmt.Errorf("bitmap list[%d]: %w", i, err)
		}
	}
	return nil
}

func SizeDefaultList[T any](values []T, isDefault func(T) bool, sizeItem func(T) (int, error)) (int, error) {
	state, err := ListCountState(len(values))
	if err != nil {
		return 0, err
	}
	if state == StateZero {
		return 0, nil
	}
	size := 1 + bitmapSize(len(values))
	for i, item := range values {
		if isDefault(item) {
			continue
		}
		itemSize, itemErr := sizeItem(item)
		if itemErr != nil {
			return 0, fmt.Errorf("bitmap list[%d]: %w", i, itemErr)
		}
		size += itemSize
	}
	return size, nil
}

func GetZeroListInto[T comparable](buf *bytes.Buffer, state uint8, dst []T, getItem func(*bytes.Buffer) (T, error)) ([]T, error) {
	var zero T
	return GetDefaultListInto(buf, state, dst, func() T { return zero }, getItem)
}

func SetZeroList[T comparable](buf *bytes.Buffer, state uint8, values []T, itemSize int, setItem func(*bytes.Buffer, T) error) error {
	var zero T
	return SetDefaultList(
		buf,
		state,
		values,
		func(item T) bool { return item == zero },
		func(T) (int, error) { return itemSize, nil },
		setItem,
	)
}

func SizeZeroList[T comparable](values []T, itemSize int) (int, error) {
	var zero T
	return SizeDefaultList(
		values,
		func(item T) bool { return item == zero },
		func(T) (int, error) { return itemSize, nil },
	)
}

func GetDefaultPtrListInto[T any](buf *bytes.Buffer, state uint8, dst []*T, defaultItem func() *T, getItem func(*bytes.Buffer, *T) error) ([]*T, error) {
	count, err := getListCount(buf, state)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		if dst != nil {
			return dst[:0], nil
		}
		return nil, nil
	}
	bitmap, err := readBitmap(buf, count, "bitmap ptr list")
	if err != nil {
		return nil, err
	}
	if cap(dst) >= count {
		dst = dst[:count]
	} else {
		dst = make([]*T, count)
	}
	for i := 0; i < count; i++ {
		if !bitmapBit(bitmap, i) {
			dst[i] = nil
			continue
		}
		item := dst[i]
		if item == nil {
			item = defaultItem()
		}
		if err := getItem(buf, item); err != nil {
			return nil, fmt.Errorf("bitmap list[%d]: %w", i, err)
		}
		dst[i] = item
	}
	return dst, nil
}

func SetDefaultPtrList[T any](buf *bytes.Buffer, state uint8, values []*T, typeName string, validate func(*T) error, isZero func(*T) bool, sizeItem func(*T) (int, error), setItem func(*bytes.Buffer, *T) error) error {
	canonical, err := ListCountState(len(values))
	if err != nil {
		return err
	}
	if state != canonical {
		return fmt.Errorf("%s list state %d is not canonical for count %d", typeName, state, len(values))
	}
	if err := setListCount(buf, state, len(values)); err != nil {
		return err
	}
	if len(values) == 0 {
		return nil
	}
	bitmap, _ := writeBitmapFromDefaults(values, isZero)
	if _, err := buf.Write(bitmap); err != nil {
		return err
	}
	for i, item := range values {
		if isZero(item) {
			continue
		}
		if err := validate(item); err != nil {
			return fmt.Errorf("%s list[%d]: %w", typeName, i, err)
		}
		if _, err := sizeItem(item); err != nil {
			return fmt.Errorf("%s list[%d]: %w", typeName, i, err)
		}
		if err := setItem(buf, item); err != nil {
			return fmt.Errorf("%s list[%d]: %w", typeName, i, err)
		}
	}
	return nil
}

func SizeDefaultPtrList[T any](values []*T, typeName string, validate func(*T) error, isZero func(*T) bool, sizeItem func(*T) (int, error)) (int, error) {
	state, err := ListCountState(len(values))
	if err != nil {
		return 0, err
	}
	if state == StateZero {
		return 0, nil
	}
	size := 1 + bitmapSize(len(values))
	for i, item := range values {
		if isZero(item) {
			continue
		}
		if err := validate(item); err != nil {
			return 0, fmt.Errorf("%s list[%d]: %w", typeName, i, err)
		}
		itemSize, itemErr := sizeItem(item)
		if itemErr != nil {
			return 0, fmt.Errorf("%s list[%d]: %w", typeName, i, itemErr)
		}
		size += itemSize
	}
	return size, nil
}

func SizeNullableList[T any](values []T, isNull func(T) bool, sizeItem func(T) (int, error)) (int, error) {
	state, err := ListCountState(len(values))
	if err != nil || state == StateZero {
		return 0, err
	}
	size := 1 + bitmapSize(len(values))
	for index, value := range values {
		if isNull(value) {
			continue
		}
		itemSize, itemErr := sizeItem(value)
		if itemErr != nil {
			return 0, fmt.Errorf("nullable list[%d]: %w", index, itemErr)
		}
		size += itemSize
	}
	return size, nil
}

func SetNullableList[T any](buf *bytes.Buffer, state uint8, values []T, isNull func(T) bool, sizeItem func(T) (int, error), setItem func(*bytes.Buffer, T) error) error {
	canonical, err := ListCountState(len(values))
	if err != nil {
		return err
	}
	if state != canonical {
		return fmt.Errorf("nullable list state %d is not canonical for count %d", state, len(values))
	}
	if err := setListCount(buf, state, len(values)); err != nil || len(values) == 0 {
		return err
	}
	bitmap := make([]byte, bitmapSize(len(values)))
	for index, value := range values {
		if isNull(value) {
			bitmap[index/8] |= 1 << (7 - index%8)
		}
	}
	if _, err := buf.Write(bitmap); err != nil {
		return err
	}
	for index, value := range values {
		if isNull(value) {
			continue
		}
		if _, err := sizeItem(value); err != nil {
			return fmt.Errorf("nullable list[%d]: %w", index, err)
		}
		if err := setItem(buf, value); err != nil {
			return fmt.Errorf("nullable list[%d]: %w", index, err)
		}
	}
	return nil
}

func GetNullableList[T any](buf *bytes.Buffer, state uint8, getItem func(*bytes.Buffer) (T, error), nullValue func() T) ([]T, error) {
	count, err := getListCount(buf, state)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return []T{}, nil
	}
	bitmap, err := readBitmap(buf, count, "nullable list")
	if err != nil {
		return nil, err
	}
	values := make([]T, count)
	for index := range values {
		if bitmapBit(bitmap, index) {
			values[index] = nullValue()
			continue
		}
		value, itemErr := getItem(buf)
		if itemErr != nil {
			return nil, fmt.Errorf("nullable list[%d]: %w", index, itemErr)
		}
		values[index] = value
	}
	return values, nil
}

func readStateBlock(buf *bytes.Buffer, count int, kind string) ([]uint8, error) {
	size := itemHeaderSize(count)
	if buf.Len() < size {
		return nil, fmt.Errorf("%s not enough data: %d - %d", kind, buf.Len(), size)
	}
	data := buf.Next(size)
	states := make([]uint8, count)
	reader := NewBitReader(data, count*2)
	for i := 0; i < count; i++ {
		state, err := reader.ReadBits(2)
		if err != nil {
			return nil, err
		}
		states[i] = state
	}
	if err := ValidatePaddingZero(data, count*2, "state block"); err != nil {
		return nil, err
	}
	return states, nil
}

func writeStateBlock(states []uint8) ([]byte, error) {
	data := make([]byte, itemHeaderSize(len(states)))
	bitOffset := 0
	for _, state := range states {
		if state > 0x03 {
			return nil, fmt.Errorf("invalid state: %d", state)
		}
		for shift := 1; shift >= 0; shift-- {
			bit := (state >> shift) & 1
			byteIndex := bitOffset / 8
			bitIndex := 7 - (bitOffset % 8)
			data[byteIndex] |= bit << bitIndex
			bitOffset++
		}
	}
	return data, nil
}

func GetTextListInto(buf *bytes.Buffer, state uint8, dst []string) ([]string, error) {
	count, err := getListCount(buf, state)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		if dst != nil {
			return dst[:0], nil
		}
		return nil, nil
	}
	if cap(dst) >= count {
		dst = dst[:count]
	} else {
		dst = make([]string, count)
	}
	for i := range dst {
		item, itemErr := GetText(buf)
		if itemErr != nil {
			return nil, fmt.Errorf("text list[%d]: %w", i, itemErr)
		}
		dst[i] = item
	}
	return dst, nil
}

func SetTextList(buf *bytes.Buffer, state uint8, values []string) error {
	canonical, err := ListCountState(len(values))
	if err != nil {
		return err
	}
	if state != canonical {
		return fmt.Errorf("text list state %d is not canonical for count %d", state, len(values))
	}
	if err := setListCount(buf, state, len(values)); err != nil {
		return err
	}
	if len(values) == 0 {
		return nil
	}
	for i, item := range values {
		if err := SetText(buf, item); err != nil {
			return fmt.Errorf("text list[%d]: %w", i, err)
		}
	}
	return nil
}

func SizeTextList(values []string) (int, error) {
	state, err := ListCountState(len(values))
	if err != nil {
		return 0, err
	}
	if state == StateZero {
		return 0, nil
	}
	size := 1
	for i, item := range values {
		itemSize, itemErr := SizeText(item)
		if itemErr != nil {
			return 0, fmt.Errorf("text list[%d]: %w", i, itemErr)
		}
		size += itemSize
	}
	return size, nil
}

func SizeMapBody[K comparable, V any](values map[K]V, encodeKey func(K) ([]byte, error), sizeValue func(V) (int, error)) (int, error) {
	if len(values) > 255 {
		return 0, fmt.Errorf("map count exceeds u8 max: %d", len(values))
	}
	if len(values) == 0 {
		return 0, nil
	}
	size := 1
	seen := make(map[string]struct{}, len(values))
	for key, value := range values {
		keyBytes, err := encodeKey(key)
		if err != nil {
			return 0, fmt.Errorf("map key: %w", err)
		}
		canonical := string(keyBytes)
		if _, ok := seen[canonical]; ok {
			return 0, fmt.Errorf("distinct map keys have identical encoded bytes")
		}
		seen[canonical] = struct{}{}
		valueSize, err := sizeValue(value)
		if err != nil {
			return 0, fmt.Errorf("map value: %w", err)
		}
		size += len(keyBytes) + valueSize
	}
	return size, nil
}

func SetMapBody[K comparable, V any](buf *bytes.Buffer, values map[K]V, encodeKey func(K) ([]byte, error), setValue func(*bytes.Buffer, V) error) error {
	if len(values) > 255 {
		return fmt.Errorf("map count exceeds u8 max: %d", len(values))
	}
	if len(values) == 0 {
		return nil
	}
	type entry struct {
		key     K
		encoded []byte
	}
	entries := make([]entry, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for key := range values {
		encoded, err := encodeKey(key)
		if err != nil {
			return fmt.Errorf("map key: %w", err)
		}
		canonical := string(encoded)
		if _, ok := seen[canonical]; ok {
			return fmt.Errorf("distinct map keys have identical encoded bytes")
		}
		seen[canonical] = struct{}{}
		entries = append(entries, entry{key: key, encoded: encoded})
	}
	slices.SortFunc(entries, func(left, right entry) int { return bytes.Compare(left.encoded, right.encoded) })
	start := buf.Len()
	if err := SetU8(buf, uint8(len(entries))); err != nil {
		buf.Truncate(start)
		return err
	}
	for _, item := range entries {
		if _, err := buf.Write(item.encoded); err != nil {
			buf.Truncate(start)
			return err
		}
		if err := setValue(buf, values[item.key]); err != nil {
			buf.Truncate(start)
			return fmt.Errorf("map value: %w", err)
		}
	}
	return nil
}

func GetMapBody[K comparable, V any](buf *bytes.Buffer, count int, getKey func(*bytes.Buffer) (K, error), getValue func(*bytes.Buffer) (V, error)) (map[K]V, error) {
	if count <= 0 || count > 255 {
		return nil, fmt.Errorf("map count is outside u8 range: %d", count)
	}
	values := make(map[K]V, count)
	for i := 0; i < count; i++ {
		key, err := getKey(buf)
		if err != nil {
			return nil, fmt.Errorf("map key[%d]: %w", i, err)
		}
		if _, exists := values[key]; exists {
			return nil, fmt.Errorf("duplicate decoded map key at entry %d", i)
		}
		value, err := getValue(buf)
		if err != nil {
			return nil, fmt.Errorf("map value[%d]: %w", i, err)
		}
		values[key] = value
	}
	return values, nil
}

func SizeNullableMapBody[K comparable, V any](values map[K]V, encodeKey func(K) ([]byte, error), isNull func(V) bool, sizeValue func(V) (int, error)) (int, error) {
	if len(values) > 255 {
		return 0, fmt.Errorf("map count exceeds u8 max: %d", len(values))
	}
	if len(values) == 0 {
		return 0, nil
	}
	size := 1 + bitmapSize(len(values))
	seen := make(map[string]struct{}, len(values))
	for key, value := range values {
		encoded, err := encodeKey(key)
		if err != nil {
			return 0, fmt.Errorf("map key: %w", err)
		}
		canonical := string(encoded)
		if _, ok := seen[canonical]; ok {
			return 0, fmt.Errorf("distinct map keys have identical encoded bytes")
		}
		seen[canonical] = struct{}{}
		if !isNull(value) {
			valueSize, err := sizeValue(value)
			if err != nil {
				return 0, fmt.Errorf("map value: %w", err)
			}
			size += valueSize
		}
		size += len(encoded)
	}
	return size, nil
}

func SetNullableMapBody[K comparable, V any](buf *bytes.Buffer, values map[K]V, encodeKey func(K) ([]byte, error), isNull func(V) bool, setValue func(*bytes.Buffer, V) error) error {
	if len(values) > 255 {
		return fmt.Errorf("map count exceeds u8 max: %d", len(values))
	}
	if len(values) == 0 {
		return nil
	}
	type entry struct {
		key     K
		encoded []byte
	}
	entries := make([]entry, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for key := range values {
		encoded, err := encodeKey(key)
		if err != nil {
			return fmt.Errorf("map key: %w", err)
		}
		canonical := string(encoded)
		if _, ok := seen[canonical]; ok {
			return fmt.Errorf("distinct map keys have identical encoded bytes")
		}
		seen[canonical] = struct{}{}
		entries = append(entries, entry{key: key, encoded: encoded})
	}
	slices.SortFunc(entries, func(a, b entry) int { return bytes.Compare(a.encoded, b.encoded) })
	start := buf.Len()
	if err := SetU8(buf, uint8(len(entries))); err != nil {
		return err
	}
	bitmap := make([]byte, bitmapSize(len(entries)))
	for index, item := range entries {
		if isNull(values[item.key]) {
			bitmap[index/8] |= 1 << (7 - index%8)
		}
	}
	if _, err := buf.Write(bitmap); err != nil {
		buf.Truncate(start)
		return err
	}
	for index, item := range entries {
		if _, err := buf.Write(item.encoded); err != nil {
			buf.Truncate(start)
			return err
		}
		value := values[item.key]
		if isNull(value) {
			continue
		}
		if err := setValue(buf, value); err != nil {
			buf.Truncate(start)
			return fmt.Errorf("map value[%d]: %w", index, err)
		}
	}
	return nil
}

func GetNullableMapBody[K comparable, V any](buf *bytes.Buffer, count int, getKey func(*bytes.Buffer) (K, error), getValue func(*bytes.Buffer) (V, error), nullValue func() V) (map[K]V, error) {
	if count <= 0 || count > 255 {
		return nil, fmt.Errorf("map count is outside u8 range: %d", count)
	}
	bitmap, err := readBitmap(buf, count, "nullable map")
	if err != nil {
		return nil, err
	}
	values := make(map[K]V, count)
	for index := 0; index < count; index++ {
		key, err := getKey(buf)
		if err != nil {
			return nil, fmt.Errorf("map key[%d]: %w", index, err)
		}
		if _, ok := values[key]; ok {
			return nil, fmt.Errorf("duplicate decoded map key at entry %d", index)
		}
		if bitmapBit(bitmap, index) {
			values[key] = nullValue()
			continue
		}
		value, err := getValue(buf)
		if err != nil {
			return nil, fmt.Errorf("map value[%d]: %w", index, err)
		}
		values[key] = value
	}
	return values, nil
}

func SizeValueList[T any](values []T, sizeItem func(T) (int, error)) (int, error) {
	size := 0
	for i, value := range values {
		itemSize, err := sizeItem(value)
		if err != nil {
			return 0, fmt.Errorf("value list[%d]: %w", i, err)
		}
		size += itemSize
	}
	return size, nil
}

func SetValueList[T any](buf *bytes.Buffer, values []T, setItem func(*bytes.Buffer, T) error) error {
	for i, value := range values {
		if err := setItem(buf, value); err != nil {
			return fmt.Errorf("value list[%d]: %w", i, err)
		}
	}
	return nil
}

func GetValueList[T any](buf *bytes.Buffer, count int, getItem func(*bytes.Buffer) (T, error)) ([]T, error) {
	if count < 0 {
		return nil, fmt.Errorf("value list count is negative: %d", count)
	}
	values := make([]T, count)
	for i := range values {
		value, err := getItem(buf)
		if err != nil {
			return nil, fmt.Errorf("value list[%d]: %w", i, err)
		}
		values[i] = value
	}
	return values, nil
}

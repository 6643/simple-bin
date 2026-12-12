package internal

import (
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoRuntimeRendersMapBodyHelpers(t *testing.T) {
	source := renderGoRuntimeSource()
	for _, required := range []string{
		"func SizeMapBody[K comparable, V any]",
		"func SetMapBody[K comparable, V any]",
		"func GetMapBody[K comparable, V any]",
		"func SizeValueList[T any]",
		"func SetValueList[T any]",
		"func GetValueList[T any]",
		"distinct map keys have identical encoded bytes",
		"duplicate decoded map key",
	} {
		if !strings.Contains(source, required) {
			t.Errorf("runtime source is missing %q", required)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "runtime.go", source, parser.AllErrors); err != nil {
		t.Fatalf("runtime source does not parse: %v", err)
	}
}

func TestGoRuntimeMapBodyBehavior(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module runtimecheck\n\ngo 1.26.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "runtime.go"), []byte(renderGoRuntimeSource()), 0o600); err != nil {
		t.Fatal(err)
	}
	const tests = `package sb

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func byteKey(key int) ([]byte, error) { return []byte{byte(key)}, nil }
func byteValue(buf *bytes.Buffer, value byte) error { return buf.WriteByte(value) }
func readByte(buf *bytes.Buffer) (byte, error) { return GetU8(buf) }
func intKey(buf *bytes.Buffer) (int, error) { value, err := GetU8(buf); return int(value), err }

func TestSortedMapAndAnyInputOrder(t *testing.T) {
	values := map[int]byte{9: 90, 2: 20, 5: 50}
	size, err := SizeMapBody(values, byteKey, func(byte) (int, error) { return 1, nil })
	if err != nil || size != 7 { t.Fatalf("size = %d, %v", size, err) }
	var encoded bytes.Buffer
	if err := SetMapBody(&encoded, values, byteKey, byteValue); err != nil { t.Fatal(err) }
	if got, want := encoded.Bytes(), []byte{3, 2, 20, 5, 50, 9, 90}; !reflect.DeepEqual(got, want) { t.Fatalf("encoded = %v, want %v", got, want) }
	if _, err := GetU8(&encoded); err != nil { t.Fatal(err) }
	decoded, err := GetMapBody(&encoded, 3, intKey, readByte)
	if err != nil || !reflect.DeepEqual(decoded, values) { t.Fatalf("decoded = %v, %v", decoded, err) }
	unsorted := bytes.NewBuffer([]byte{9, 90, 2, 20, 5, 50})
	decoded, err = GetMapBody(unsorted, 3, intKey, readByte)
	if err != nil || !reflect.DeepEqual(decoded, values) { t.Fatalf("unsorted decoded = %v, %v", decoded, err) }
}

func TestHeaderSupportsZeroWidthFields(t *testing.T) {
	widths := []uint8{0, 1}
	var header [1]byte
	if err := WriteHeader(header[:], widths, []uint8{0, 1}); err != nil { t.Fatal(err) }
	if header[0] != 0x80 { t.Fatalf("header = %02x, want 80", header[0]) }
	var values [2]uint8
	if err := ReadHeader(header[:], widths, values[:], "header"); err != nil { t.Fatal(err) }
	if values != [2]uint8{0, 1} { t.Fatalf("states = %v", values) }
	if err := WriteHeader(header[:], widths, []uint8{1, 1}); err == nil { t.Fatal("zero-width state accepted nonzero value") }
}

func TestMapCollisionsDuplicatesAndCounts(t *testing.T) {
	collision := map[int]byte{1: 1, 257: 2}
	if _, err := SizeMapBody(collision, byteKey, func(byte) (int, error) { return 1, nil }); err == nil { t.Fatal("SizeMapBody accepted encoded-key collision") }
	var buf bytes.Buffer
	if err := SetMapBody(&buf, collision, byteKey, byteValue); err == nil { t.Fatal("SetMapBody accepted encoded-key collision") }
	duplicate := bytes.NewBuffer([]byte{1, 11, 1, 22})
	if _, err := GetMapBody(duplicate, 2, intKey, readByte); err == nil { t.Fatal("GetMapBody accepted duplicate decoded keys") }
	if _, err := GetMapBody(bytes.NewBuffer(nil), 0, intKey, readByte); err == nil { t.Fatal("GetMapBody accepted zero body count") }
	emptySize, err := SizeMapBody(map[int]byte{}, byteKey, func(byte) (int, error) { return 1, nil })
	if err != nil || emptySize != 0 { t.Fatalf("empty map size = %d, %v", emptySize, err) }
	var emptyBuffer bytes.Buffer
	if err := SetMapBody(&emptyBuffer, map[int]byte{}, byteKey, byteValue); err != nil || emptyBuffer.Len() != 0 { t.Fatalf("empty map output = %v, %v", emptyBuffer.Bytes(), err) }
	partial := bytes.NewBuffer([]byte{0xAA})
	if err := SetMapBody(partial, map[int]byte{1: 1}, byteKey, func(*bytes.Buffer, byte) error { return errors.New("set failed") }); err == nil { t.Fatal("SetMapBody swallowed value callback error") }
	if !bytes.Equal(partial.Bytes(), []byte{0xAA}) { t.Fatalf("SetMapBody left partial output after failure: %v", partial.Bytes()) }
	max := make(map[int]byte, 255)
	for i := 0; i < 255; i++ { max[i] = byte(i) }
	if _, err := SizeMapBody(max, byteKey, func(byte) (int, error) { return 1, nil }); err != nil { t.Fatal(err) }
	buf.Reset()
	if err := SetMapBody(&buf, max, byteKey, byteValue); err != nil || buf.Len() != 511 || buf.Bytes()[0] != 255 { t.Fatalf("255 entries: len=%d err=%v", buf.Len(), err) }
	max[255] = 0
	if _, err := SizeMapBody(max, byteKey, func(byte) (int, error) { return 1, nil }); err == nil { t.Fatal("SizeMapBody accepted 256 entries") }
	if err := SetMapBody(&buf, max, byteKey, byteValue); err == nil { t.Fatal("SetMapBody accepted 256 entries") }
}

func TestNestedValueListsAndTruncatedInput(t *testing.T) {
	nested := [][]byte{{1, 2}, {}, {9}}
	size, err := SizeValueList(nested, func(value []byte) (int, error) { return 1 + len(value), nil })
	if err != nil || size != 6 { t.Fatalf("nested size = %d, %v", size, err) }
	set := func(buf *bytes.Buffer, value []byte) error { if err := SetU8(buf, uint8(len(value))); err != nil { return err }; _, err := buf.Write(value); return err }
	get := func(buf *bytes.Buffer) ([]byte, error) { count, err := GetU8(buf); if err != nil { return nil, err }; if buf.Len() < int(count) { return nil, bytes.ErrTooLarge }; return append([]byte{}, buf.Next(int(count))...), nil }
	var buf bytes.Buffer
	if err := SetValueList(&buf, nested, set); err != nil { t.Fatal(err) }
	decoded, err := GetValueList(&buf, len(nested), get)
	if err != nil || !reflect.DeepEqual(decoded, nested) { t.Fatalf("nested decoded = %v, %v", decoded, err) }
	if _, err := GetValueList(bytes.NewBuffer([]byte{2, 1}), 1, get); err == nil { t.Fatal("GetValueList accepted truncated input") }
	if _, err := GetMapBody(bytes.NewBuffer([]byte{1}), 1, intKey, readByte); err == nil { t.Fatal("GetMapBody accepted truncated input") }
}

func TestTextAndBinUseFixedU16Lengths(t *testing.T) {
	for _, testCase := range []struct { value string; want []byte }{
		{"", []byte{0, 0}},
		{"a", []byte{1, 0, 'a'}},
	} {
		var buf bytes.Buffer
		if err := SetText(&buf, testCase.value); err != nil { t.Fatal(err) }
		if !bytes.Equal(buf.Bytes(), testCase.want) { t.Fatalf("SetText(%q) = %v, want %v", testCase.value, buf.Bytes(), testCase.want) }
		decoded, err := GetText(&buf)
		if err != nil || decoded != testCase.value { t.Fatalf("GetText(%q) = %q, %v", testCase.value, decoded, err) }
	}
	largeText := strings.Repeat("x", 256)
	var textBuf bytes.Buffer
	if err := SetText(&textBuf, largeText); err != nil { t.Fatal(err) }
	if !bytes.Equal(textBuf.Bytes()[:2], []byte{0, 1}) { t.Fatalf("256-byte text prefix = %v", textBuf.Bytes()[:2]) }

	for _, value := range [][]byte{{}, {'a'}, make([]byte, 256)} {
		var buf bytes.Buffer
		if err := SetBin(&buf, value); err != nil { t.Fatal(err) }
		if len(value) == 0 && !bytes.Equal(buf.Bytes(), []byte{0, 0}) { t.Fatalf("empty bin = %v", buf.Bytes()) }
		if len(value) == 1 && !bytes.Equal(buf.Bytes()[:2], []byte{1, 0}) { t.Fatalf("one-byte bin prefix = %v", buf.Bytes()[:2]) }
		if len(value) == 256 && !bytes.Equal(buf.Bytes()[:2], []byte{0, 1}) { t.Fatalf("256-byte bin prefix = %v", buf.Bytes()[:2]) }
		decoded, err := GetBin(&buf)
		if err != nil || !bytes.Equal(decoded, value) { t.Fatalf("GetBin length %d: decoded length %d, %v", len(value), len(decoded), err) }
	}
}
`
	if err := os.WriteFile(filepath.Join(dir, "runtime_test.go"), []byte(tests), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-v", "./...")
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated runtime tests failed: %v\n%s", err, output)
	}
}

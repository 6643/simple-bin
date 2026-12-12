import { describe, test } from "node:test";
import assert from "node:assert/strict";
import { eqMapFixture, getMapFixture, newMapFixture, setMapFixture } from "./struct_map_fixture.ts";
import { OrderStatus, SimOperator } from "./enum.ts";
import { getRecharge, newRecharge, setRecharge } from "./struct_recharge.ts";
import { newSim, setSim } from "./struct_sim.ts";
import { newSimInfo } from "./struct_sim_info.ts";

import {
    Buffer,
    decodeBitmap,
    encodeBitmap,
    encodeStateBlock,
    decodeStateBlock,
    getF32,
    getF64,
    getBin,
    getText,
    getListCount,
    headerSize,
    readHeader,
    StateU16,
    setF32,
    setF64,
    setI16,
    setI32,
    setI64,
    setI8,
    setBin,
    setText,
    setU16,
    setU24,
    setU32,
    setU64,
    setU8,
    StateU8,
    validatePaddingZero,
    writeHeader,
} from "./type.ts";

const encodeGameWireForTest = (id: number, name: string): Uint8Array => {
    const [header, headerErr] = writeHeader([1, 0], [id !== 0 ? 1 : 0, 0]);
    if (headerErr !== undefined) throw headerErr;

    const buf = new Buffer();
    assert.equal(buf.write(header), null);
    if (id !== 0) assert.equal(setU32(buf, id), null);
    assert.equal(setText(buf, name), null);
    return buf.bytes;
};

describe("runtime header helpers", () => {
    test("./type keeps representative runtime exports usable", () => {
        const [header, headerErr] = writeHeader([1, 1], [1, 0]);
        assert.equal(headerErr, undefined);
        assert.deepEqual(Array.from(header), [0x80]);

        const textBuf = new Buffer(new Uint8Array([0x02, 0x00, 0x68, 0x69]));
        const [text, textErr] = getText(textBuf);
        assert.equal(textErr, null);
        assert.equal(text, "hi");

        const binBuf = new Buffer();
        assert.equal(setBin(binBuf, new Uint8Array([0x01, 0x02])), null);
        assert.deepEqual(binBuf.bytes, new Uint8Array([0x02, 0x00, 0x01, 0x02]));
    });

    test("protocol Game vectors match spec bytes", () => {
        assert.deepEqual(encodeGameWireForTest(0, "lol"), new Uint8Array([0x00, 0x03, 0x00, 0x6c, 0x6f, 0x6c]));
        assert.deepEqual(encodeGameWireForTest(7, ""), new Uint8Array([0x80, 0x07, 0x00, 0x00, 0x00, 0x00, 0x00]));
        assert.deepEqual(encodeGameWireForTest(7, "lol"), new Uint8Array([0x80, 0x07, 0x00, 0x00, 0x00, 0x03, 0x00, 0x6c, 0x6f, 0x6c]));
    });

    test("readHeader rejects oversized header bytes with Go-compatible error", () => {
        const [, err] = readHeader(new Uint8Array([0x80, 0x00]), [1, 2, 1], "demo header");

        assert.equal(err?.message, "demo header invalid header size: 2 != 1");
    });

    test("readHeader rejects undersized header bytes with Go-compatible error", () => {
        const [, err] = readHeader(new Uint8Array(0), [1, 2, 1], "demo header");

        assert.equal(err?.message, "demo header invalid header size: 0 != 1");
    });

    test("readHeader rejects invalid field width with Go-compatible error", () => {
        const [, err] = readHeader(new Uint8Array([0x00]), [1, 3], "demo header");

        assert.equal(err?.message, "demo header: header field[1] invalid width: 3");
    });

    test("writeHeader rejects invalid field width with Go-compatible error", () => {
        const [, err] = writeHeader([1, 3], [1, 0]);

        assert.equal(err?.message, "header field[1] invalid width: 3");
    });

    test("writeHeader returns exact-sized bytes that readHeader roundtrips", () => {
        const widths = [2, 2, 2, 2, 1, 1] as const;
        const values = [1, 2, 3, 0, 1, 0] as const;
        const [header, writeErr] = writeHeader(widths, values);

        assert.equal(writeErr, undefined);
        assert.equal(header.byteLength, headerSize(widths.reduce((sum, width) => sum + width, 0)));

        const [decoded, readErr] = readHeader(header, widths, "demo header");
        assert.equal(readErr, undefined);
        assert.deepEqual(decoded, [...values]);
    });

	test("header bit packing across a byte boundary", () => {
		const [header, writeErr] = writeHeader([1, 2, 2, 2, 2], [1, 1, 2, 0, 1]);

		assert.equal(writeErr, undefined);
		assert.deepEqual(Array.from(header), [0xB0, 0x80]);

		const [decoded, readErr] = readHeader(header, [1, 2, 2, 2, 2], "Demo header");
		assert.equal(readErr, undefined);
		assert.deepEqual(decoded, [1, 1, 2, 0, 1]);
	});
});

describe("runtime list and block guards", () => {
    test("decodeBitmap rejects negative count with Error instead of RangeError", () => {
        const [bits, err] = decodeBitmap(new Uint8Array(0), -1);

        assert.deepEqual(bits, []);
        assert.ok((err instanceof Error));
        assert.ok(!(err instanceof RangeError));
        assert.equal(err?.message, "bitmap invalid count: -1");
    });

    test("decodeStateBlock rejects negative count with Error instead of RangeError", () => {
        const [states, err] = decodeStateBlock(new Uint8Array(0), -1);

        assert.deepEqual(states, []);
        assert.ok((err instanceof Error));
        assert.ok(!(err instanceof RangeError));
        assert.equal(err?.message, "state block invalid count: -1");
    });

    test("getListCount reports encoded zero count", () => {
        const buf = new Buffer(new Uint8Array([0x00]));

        const [, err] = getListCount(buf, StateU8);
        assert.equal(err?.message, "list count state 1 encoded zero count");
    });

    test("getListCount rejects illegal list state", () => {
        const buf = new Buffer(new Uint8Array(0));

        const [, err] = getListCount(buf, 2);
        assert.equal(err?.message, "list count state 2 is illegal");
    });

    test("validatePaddingZero rejects negative usedBits", () => {
        const err = validatePaddingZero(new Uint8Array([0x00]), -1, "bitmap");

        assert.equal(err?.message, "bitmap invalid used bits: -1 not in [0,8]");
    });

    test("validatePaddingZero rejects oversized usedBits", () => {
        const err = validatePaddingZero(new Uint8Array([0x00]), 9, "bitmap");

        assert.equal(err?.message, "bitmap invalid used bits: 9 not in [0,8]");
    });

	test("state block helper packs two-bit states", () => {
		const [header, err] = encodeStateBlock([1, 0, 2, 1, 0]);

		assert.equal(err, null);
		assert.deepEqual(Array.from(header), [0x49, 0x00]);

		const [states, decodeErr] = decodeStateBlock(header, 5);
		assert.equal(decodeErr, null);
		assert.deepEqual(states, [1, 0, 2, 1, 0]);
	});

	test("protocol bitmap examples match spec bytes", () => {
		assert.deepEqual(Array.from(encodeBitmap([true, true, false, false, true])), [0xC8]);
		assert.deepEqual(Array.from(encodeBitmap([false, true, false, true])), [0x50]);

		const [bits, err] = decodeBitmap(new Uint8Array([0xC8]), 5);
		assert.equal(err, null);
		assert.deepEqual(bits, [true, true, false, false, true]);
	});
});

describe("generated map codecs", () => {
    test("map output is canonical across insertion orders and nested values roundtrip", () => {
        const first = newMapFixture();
        first.values = new Map([["z", 9], ["a", 1], ["中", 3]]);
        first.byStatus = new Map([[SimOperator.Yd, "mobile"], [SimOperator.Zz, "telecom"]]);
        first.nested = new Map([["items", [new Map([[2, "two"], [1, "one"]]), new Map()]]]);
        const firstObject = newSimInfo();
        firstObject.id = 12;
        firstObject.title = "nested struct";
        first.objects = new Map([["sim", firstObject]]);
        first.binaries = new Map([["payload", new Uint8Array([1, 2, 3])]]);
        first.operators = new Map([["primary", SimOperator.Yd]]);
        first.listMaps = [new Map([[1, "one"], [2, "two"]]), new Map()];
        first.listLists = [[1, 2], [], [3]];
        const second = newMapFixture();
        second.values = new Map([["中", 3], ["a", 1], ["z", 9]]);
        second.byStatus = new Map([[SimOperator.Zz, "telecom"], [SimOperator.Yd, "mobile"]]);
        second.nested = new Map([["items", [new Map([[1, "one"], [2, "two"]]), new Map()]]]);
        const secondObject = newSimInfo();
        secondObject.id = 12;
        secondObject.title = "nested struct";
        second.objects = new Map([["sim", secondObject]]);
        second.binaries = new Map([["payload", new Uint8Array([1, 2, 3])]]);
        second.operators = new Map([["primary", SimOperator.Yd]]);
        second.listMaps = [new Map([[2, "two"], [1, "one"]]), new Map()];
        second.listLists = [[1, 2], [], [3]];
        const firstBuf = new Buffer();
        const secondBuf = new Buffer();
        assert.equal(setMapFixture(firstBuf, first), undefined);
        assert.equal(setMapFixture(secondBuf, second), undefined);
        assert.deepEqual(firstBuf.bytes, secondBuf.bytes);

        const [decoded, decodeErr] = getMapFixture(new Buffer(firstBuf.bytes));
        assert.equal(decodeErr, undefined);
        assert.deepEqual([...decoded.values].sort(([left], [right]) => left.localeCompare(right)), [...first.values].sort(([left], [right]) => left.localeCompare(right)));
        assert.deepEqual([...decoded.byStatus].sort(([left], [right]) => left - right), [...first.byStatus].sort(([left], [right]) => left - right));
        assert.deepEqual(decoded.nested.get("items")?.map((map) => [...map].sort(([left], [right]) => left - right)), first.nested.get("items")?.map((map) => [...map].sort(([left], [right]) => left - right)));
        assert.equal(eqMapFixture(first, decoded), true);
        decoded.nested.get("items")?.[0].set(1, "changed");
        assert.equal(eqMapFixture(first, decoded), false);
    });

    test("empty maps, duplicate wire keys, enum normalization collision, and count bounds", () => {
        const empty = new Buffer();
        assert.equal(setMapFixture(empty, newMapFixture()), undefined);
        assert.deepEqual(empty.bytes, new Uint8Array([0, 0]));

        const duplicate = new Buffer(new Uint8Array([0x40, 0, 2, 1, 0, 0x61, 1, 0, 0, 0, 1, 0, 0x61, 2, 0, 0, 0]));
        const [, duplicateErr] = getMapFixture(duplicate);
        assert.match(duplicateErr?.message ?? "", /duplicate/i);

        const collision = new Buffer();
        const collisionValue = newMapFixture();
        collisionValue.byStatus = new Map([[0 as SimOperator, "normalized"], [SimOperator.Zz, "canonical"]]);
        const collisionErr = setMapFixture(collision, collisionValue);
        assert.match(collisionErr?.message ?? "", /duplicate|collision/i);

        const values255 = new Map<string, number>(Array.from({ length: 255 }, (_, i) => [`k${String(i).padStart(3, "0")}`, i]));
        const boundaryValue = newMapFixture();
        boundaryValue.values = values255;
        const boundaryErr = setMapFixture(new Buffer(), boundaryValue);
        assert.equal(boundaryErr, undefined);
        values255.set("overflow", 256);
        const overflowValue = newMapFixture();
        overflowValue.values = values255;
        const overflowErr = setMapFixture(new Buffer(), overflowValue);
        assert.match(overflowErr?.message ?? "", /255|count/i);
    });

    test("single normalized enum map key remains equal after roundtrip", () => {
        const original = newMapFixture();
        original.byStatus = new Map([[0 as SimOperator, "default"]]);
        const buf = new Buffer();
        assert.equal(setMapFixture(buf, original), undefined);
        const [decoded, err] = getMapFixture(new Buffer(buf.bytes));
        assert.equal(err, undefined);
        assert.equal(eqMapFixture(original, decoded), true);
    });

    test("existing scalar and enum list wire bytes remain stable", () => {
        const value = newRecharge();
        value.type = [OrderStatus.Pending, OrderStatus.Settled];
        value.phone = ["", "x"];
        const buf = new Buffer();
        assert.equal(setRecharge(buf, value), undefined);
        assert.deepEqual(buf.bytes, new Uint8Array([0x28, 0x02, 0x40, 0x06, 0x02, 0x00, 0x00, 0x01, 0x00, 0x78]));
        const [decoded, decodeErr] = getRecharge(new Buffer(buf.bytes));
        assert.equal(decodeErr, undefined);
        assert.deepEqual(decoded.type, value.type);
        assert.deepEqual(decoded.phone, value.phone);

        const sim = newSim();
        sim.banCity = [1, 2, 0, 3];
        const firstInfo = newSimInfo();
        const secondInfo = newSimInfo();
        secondInfo.id = 7;
        secondInfo.title = "x";
        sim.info = [firstInfo, secondInfo];
        const simBuf = new Buffer();
        assert.equal(setSim(simBuf, sim), undefined);
		assert.deepEqual(simBuf.bytes, new Uint8Array([0x00, 0x00, 0x02, 0x80, 0, 0, 0, 0, 0, 0, 0, 0, 0x04, 0xd0, 0x01, 0, 0, 0, 0x02, 0, 0, 0, 0x03, 0, 0, 0, 0x02, 0x40, 0x80, 0x07, 0, 0, 0, 0x01, 0, 0x78, 0, 0, 0, 0]));
    });
});

describe("runtime numeric setters", () => {
    const numericCases: any[][] = [
        ["setU8", setU8, -1, "u8 out of range: -1"],
        ["setU8", setU8, 1.5, "u8 requires finite integer: 1.5"],
        ["setU8", setU8, Number.NaN, "u8 requires finite integer: NaN"],
        ["setU8", setU8, Number.POSITIVE_INFINITY, "u8 requires finite integer: Infinity"],
        ["setU8", setU8, 256, "u8 out of range: 256"],
        ["setI8", setI8, -129, "i8 out of range: -129"],
        ["setI8", setI8, -1.5, "i8 requires finite integer: -1.5"],
        ["setI8", setI8, Number.NaN, "i8 requires finite integer: NaN"],
        ["setI8", setI8, Number.NEGATIVE_INFINITY, "i8 requires finite integer: -Infinity"],
        ["setI8", setI8, 128, "i8 out of range: 128"],
        ["setU16", setU16, -1, "u16 out of range: -1"],
        ["setU16", setU16, 1.5, "u16 requires finite integer: 1.5"],
        ["setU16", setU16, Number.NaN, "u16 requires finite integer: NaN"],
        ["setU16", setU16, Number.POSITIVE_INFINITY, "u16 requires finite integer: Infinity"],
        ["setU16", setU16, 65536, "u16 out of range: 65536"],
        ["setI16", setI16, -32769, "i16 out of range: -32769"],
        ["setI16", setI16, -1.5, "i16 requires finite integer: -1.5"],
        ["setI16", setI16, Number.NaN, "i16 requires finite integer: NaN"],
        ["setI16", setI16, Number.NEGATIVE_INFINITY, "i16 requires finite integer: -Infinity"],
        ["setI16", setI16, 32768, "i16 out of range: 32768"],
        ["setU24", setU24, -1, "u24 out of range: -1"],
        ["setU24", setU24, 1.5, "u24 requires finite integer: 1.5"],
        ["setU24", setU24, Number.NaN, "u24 requires finite integer: NaN"],
        ["setU24", setU24, Number.POSITIVE_INFINITY, "u24 requires finite integer: Infinity"],
        ["setU24", setU24, 0x1000000, "u24 out of range: 16777216"],
        ["setU32", setU32, -1, "u32 out of range: -1"],
        ["setU32", setU32, 1.5, "u32 requires finite integer: 1.5"],
        ["setU32", setU32, Number.NaN, "u32 requires finite integer: NaN"],
        ["setU32", setU32, Number.POSITIVE_INFINITY, "u32 requires finite integer: Infinity"],
        ["setU32", setU32, 0x100000000, "u32 out of range: 4294967296"],
        ["setI32", setI32, -2147483649, "i32 out of range: -2147483649"],
        ["setI32", setI32, -1.5, "i32 requires finite integer: -1.5"],
        ["setI32", setI32, Number.NaN, "i32 requires finite integer: NaN"],
        ["setI32", setI32, Number.NEGATIVE_INFINITY, "i32 requires finite integer: -Infinity"],
        ["setI32", setI32, 2147483648, "i32 out of range: 2147483648"],

    ];
    for (const [_name, setter, value, message] of numericCases) {
        test(`${_name} rejects invalid numeric input ${String(value)}`, () => {
        const buf = new Buffer();

        const err = setter(buf, value);

        assert.ok((err instanceof Error));
        assert.equal(err?.message, message);
        assert.deepEqual(buf.bytes, new Uint8Array(0));
        });
    }

    const floatCases: any[][] = [
        ["setF32", setF32, getF32],
        ["setF64", setF64, getF64],

    ];
    for (const [_name, setter, getter] of floatCases) {
        test(`${_name} accepts finite numbers, NaN, and Infinity`, () => {
        const finiteBuf = new Buffer();
        assert.equal(setter(finiteBuf, 1.25), null);
        assert.ok((finiteBuf.bytes.byteLength > 0));
        const [finiteValue, finiteErr] = getter(new Buffer(finiteBuf.bytes));
        assert.equal(finiteErr, null);
        assert.equal(finiteValue, 1.25);

        const nanBuf = new Buffer();
        assert.equal(setter(nanBuf, Number.NaN), null);
        const [nanValue, nanErr] = getter(new Buffer(nanBuf.bytes));
        assert.equal(nanErr, null);
        assert.equal(Number.isNaN(nanValue), true);

        const infBuf = new Buffer();
        assert.equal(setter(infBuf, Number.POSITIVE_INFINITY), null);
        const [infValue, infErr] = getter(new Buffer(infBuf.bytes));
        assert.equal(infErr, null);
        assert.equal(infValue, Number.POSITIVE_INFINITY);
        });
    }

    const bigintCases: any[][] = [
        ["setU64", setU64, -1n, "u64 out of range: -1"],
        ["setU64", setU64, 0x1_0000_0000_0000_0000n, "u64 out of range: 18446744073709551616"],
        ["setI64", setI64, -0x8000_0000_0000_0001n, "i64 out of range: -9223372036854775809"],
        ["setI64", setI64, 0x8000_0000_0000_0000n, "i64 out of range: 9223372036854775808"],

    ];
    for (const [_name, setter, value, message] of bigintCases) {
        test(`${_name} returns Error instead of throwing for out-of-range bigint ${String(value)}`, () => {
        const buf = new Buffer();
        let thrown: unknown;
        let err: Error | null = null;

        try {
            err = setter(buf, value);
        } catch (cause) {
            thrown = cause;
        }

        assert.equal(thrown, undefined);
        assert.ok((err instanceof Error));
        assert.equal(err?.message, message);
        assert.deepEqual(buf.bytes, new Uint8Array(0));
        });
    }

    const nonBigintCases: any[][] = [
        ["setU64", setU64, 1 as any, "u64 requires bigint: 1"],
        ["setI64", setI64, "1" as any, "i64 requires bigint: 1"],

    ];
    for (const [_name, setter, value, message] of nonBigintCases) {
        test(`${_name} returns Error instead of throwing for non-bigint input ${String(value)}`, () => {
        const buf = new Buffer();
        let thrown: unknown;
        let err: Error | null = null;

        try {
            err = setter(buf, value);
        } catch (cause) {
            thrown = cause;
        }

        assert.equal(thrown, undefined);
        assert.ok((err instanceof Error));
        assert.equal(err?.message, message);
        assert.deepEqual(buf.bytes, new Uint8Array(0));
        });
    }
});

describe("runtime text UTF-8 semantics", () => {
    test("getText rejects invalid UTF-8 bytes", () => {
        const buf = new Buffer(new Uint8Array([0x01, 0x00, 0xff]));

        const [, err] = getText(buf);

        assert.ok((err instanceof Error));
    });

    test("setText rejects invalid UTF-8 input", () => {
        const buf = new Buffer();

        const err = setText(buf, "\ud800");

        assert.ok((err instanceof Error));
    });

    test("valid UTF-8 text roundtrips", () => {
        const writeBuf = new Buffer();
        const value = "你好, runtime";

        assert.equal(setText(writeBuf, value), null);

        const [got, err] = getText(new Buffer(writeBuf.bytes));
        assert.equal(err, null);
        assert.equal(got, value);
    });

	test("text uses u16 lengths and accepts empty values", () => {
		const empty = new Buffer();
		assert.equal(setText(empty, ""), null);
		assert.deepEqual(empty.bytes, new Uint8Array([0, 0]));
		assert.deepEqual(getText(new Buffer(empty.bytes)), ["", null]);

		const long = new Buffer();
		assert.equal(setText(long, "x".repeat(256)), null);
		assert.deepEqual(long.bytes.subarray(0, 2), new Uint8Array([0, 1]));
	});

	test("bin uses u16 lengths and rejects values above 65535 bytes", () => {
		const empty = new Buffer();
		assert.equal(setBin(empty, new Uint8Array()), null);
		assert.deepEqual(empty.bytes, new Uint8Array([0, 0]));
		assert.deepEqual(getBin(new Buffer(empty.bytes)), [new Uint8Array(), null]);

		const tooLong = setBin(new Buffer(), new Uint8Array(0x10000));
		assert.match(tooLong?.message ?? "", /65535|u16/i);
	});
});

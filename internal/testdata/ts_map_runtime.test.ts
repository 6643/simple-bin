import assert from "node:assert/strict";
import { test } from "node:test";

import { Buffer, getU8, setU8 } from "./runtime_base.ts";
import { getBin, setBin } from "./runtime_bin.ts";
import { getMapBody, setMapBody, sizeMapBody } from "./runtime_map.ts";
import { getText, setText } from "./runtime_text.ts";

const encodeTextKey = (value: string): [Uint8Array, Error | undefined] => {
    const buf = new Buffer();
    const valueErr = setText(buf, value);
    return [buf.bytes, valueErr === null ? undefined : valueErr];
};

const getTextKey = (buf: Buffer): [string, Error | undefined] => {
    const [value, valueErr] = getText(buf);
    return [value, valueErr === null ? undefined : valueErr];
};

const encodeU8 = (value: number): [Uint8Array, Error | undefined] => {
    const buf = new Buffer();
    const err = setU8(buf, value);
    return [buf.bytes, err === null ? undefined : err];
};

const getU8Value = (buf: Buffer): [number, Error | undefined] => {
    const [value, err] = getU8(buf);
    return [value, err === null ? undefined : err];
};

const setU8Value = (buf: Buffer, value: number): Error | undefined => {
    const err = setU8(buf, value);
    return err === null ? undefined : err;
};

const setBinary = (buf: Buffer, value: Uint8Array): Error | undefined => {
    const valueErr = setBin(buf, value);
    return valueErr === null ? undefined : valueErr;
};

const getBinary = (buf: Buffer): [Uint8Array, Error | undefined] => {
    const [value, valueErr] = getBin(buf);
    return [value, valueErr === null ? undefined : valueErr];
};

test("map body writes values and sorts canonical encoded keys", () => {
    const values = new Map([["z", 9], ["a", 1]]);
    const [size, sizeErr] = sizeMapBody(values, encodeTextKey, (value) => [1, undefined]);
    assert.equal(sizeErr, undefined);
    assert.equal(size, 9);

    const buf = new Buffer();
    assert.equal(setMapBody(buf, values, encodeTextKey, setU8Value), undefined);
    const [count] = getU8(buf);
    assert.equal(count, 2);
    const decoded = getMapBody(buf, count, getTextKey, getU8Value);
    assert.equal(decoded[1], undefined);
    assert.deepEqual([...decoded[0]], [["a", 1], ["z", 9]]);
});

test("map body round trips text and binary values", () => {
    const textValues = new Map([["hello", "world"]]);
    const textBuf = new Buffer();
    assert.equal(setMapBody(textBuf, textValues, encodeTextKey, (buf, value) => {
        return setText(buf, value) ?? undefined;
    }), undefined);
    const [textCount] = getU8(textBuf);
    const textDecoded = getMapBody(textBuf, textCount, getTextKey, (buf) => {
        const [value, valueErr] = getText(buf);
        return [value, valueErr === null ? undefined : valueErr];
    });
    assert.deepEqual([...textDecoded[0]], [["hello", "world"]]);

    const bytes = new Uint8Array([2, 3, 5, 7]);
    const binaryValues = new Map([["blob", bytes]]);
    const binaryBuf = new Buffer();
    assert.equal(setMapBody(binaryBuf, binaryValues, encodeTextKey, setBinary), undefined);
    const [binaryCount] = getU8(binaryBuf);
    const binaryDecoded = getMapBody(binaryBuf, binaryCount, getTextKey, getBinary);
    assert.equal(binaryDecoded[1], undefined);
    assert.deepEqual([...binaryDecoded[0].get("blob")!], [...bytes]);
});

test("map body round trips recursive list and map values", () => {
    const setU8List = (buf: Buffer, values: number[]): Error | undefined => {
        const stateErr = setU8(buf, values.length === 0 ? 0 : 1);
        if (stateErr !== null || values.length === 0) return stateErr === null ? undefined : stateErr;
        const countErr = setU8(buf, values.length);
        if (countErr !== null) return countErr;
        for (const value of values) {
            const err = setU8(buf, value);
            if (err !== null) return err;
        }
        return undefined;
    };
    const getU8List = (buf: Buffer): [number[], Error | undefined] => {
        const [state, stateErr] = getU8(buf);
        if (stateErr !== null) return [[], stateErr];
        if (state === 0) return [[], undefined];
        const [count, countErr] = getU8(buf);
        if (countErr !== null) return [[], countErr];
        const values: number[] = [];
        for (let i = 0; i < count; i++) {
            const [value, err] = getU8(buf);
            if (err !== null) return [[], err];
            values.push(value);
        }
        return [values, undefined];
    };

    const nested = new Map([["inner", 42]]);
    const nestedSetter = (buf: Buffer, value: Map<string, number>): Error | undefined => {
        const stateErr = setU8(buf, value.size === 0 ? 0 : 1);
        if (stateErr !== null || value.size === 0) return stateErr === null ? undefined : stateErr;
        return setMapBody(buf, value, encodeTextKey, setU8Value);
    };
    const nestedGetter = (buf: Buffer): [Map<string, number>, Error | undefined] => {
        const [state, stateErr] = getU8(buf);
        if (stateErr !== null) return [new Map(), stateErr];
        if (state === 0) return [new Map(), undefined];
        const [count, countErr] = getU8(buf);
        if (countErr !== null) return [new Map(), countErr];
        return getMapBody(buf, count, getTextKey, getU8Value);
    };

    const input = new Map<string, number[] | Map<string, number>>([
        ["list", [4, 8]],
        ["map", nested],
    ]);
    const buf = new Buffer();
    assert.equal(setMapBody(buf, input, encodeTextKey, (out, value) => value instanceof Map ? nestedSetter(out, value) : setU8List(out, value)), undefined);
    const [count] = getU8(buf);
    let currentKey = "";
    const output = getMapBody(buf, count, (source) => {
        const [key, err] = getTextKey(source);
        currentKey = key;
        return [key, err];
    }, (source) => currentKey === "list" ? getU8List(source) : nestedGetter(source));
    assert.equal(output[1], undefined);
    assert.deepEqual(output[0].get("list"), [4, 8]);
    assert.deepEqual([...(output[0].get("map") as Map<string, number>)], [["inner", 42]]);
});

test("map body rejects duplicate decoded keys and encoded-key collisions", () => {
    const duplicate = new Buffer(new Uint8Array([2, 1, 7, 1, 8]));
    const [duplicateCount] = getU8(duplicate);
    const duplicateResult = getMapBody(duplicate, duplicateCount, getU8Value, getU8Value);
    assert.match(duplicateResult[1]?.message ?? "", /duplicate map key/);

    const collisionValues = new Map([[1, 10], [3, 20]]);
    const collisionKey = (value: number): [Uint8Array, Error | undefined] => [new Uint8Array([value % 2]), undefined];
    assert.match(sizeMapBody(collisionValues, collisionKey, () => [1, undefined])[1]?.message ?? "", /duplicate encoded map key/);
    const collision = new Buffer();
    assert.match(setMapBody(collision, collisionValues, collisionKey, setU8Value)?.message ?? "", /duplicate encoded map key/);
});

test("map body reports truncated input", () => {
    const truncated = new Buffer(new Uint8Array([1, 0x81]));
    const [values, err] = getMapBody(truncated, 1, getTextKey, getU8Value);
    assert.equal(values.size, 0);
    assert.ok(err);
});

test("empty maps have no body and zero-count bodies are rejected", () => {
    const buf = new Buffer();
    assert.equal(setMapBody(buf, new Map(), encodeU8, setU8Value), undefined);
    assert.deepEqual(buf.bytes, new Uint8Array());

    const [, err] = getMapBody(new Buffer(), 0, getU8Value, getU8Value);
    assert.match(err?.message ?? "", /count/i);
});

test("text and bin use fixed u16 lengths including empty values", () => {
    for (const [value, expected] of [["", [0, 0]], ["a", [1, 0, 97]]] as const) {
        const buf = new Buffer();
        assert.equal(setText(buf, value), null);
        assert.deepEqual([...buf.bytes], expected);
        assert.deepEqual(getText(buf), [value, null]);
    }

    const emptyBin = new Buffer();
    assert.equal(setBin(emptyBin, new Uint8Array()), null);
    assert.deepEqual([...emptyBin.bytes], [0, 0]);
    assert.deepEqual(getBin(emptyBin), [new Uint8Array(), null]);

    const largeBin = new Buffer();
    const bytes = new Uint8Array(256);
    assert.equal(setBin(largeBin, bytes), null);
    assert.deepEqual([...largeBin.bytes.subarray(0, 2)], [0, 1]);
    assert.deepEqual(getBin(largeBin), [bytes, null]);
});

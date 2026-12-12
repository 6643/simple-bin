import { Buffer, StateZero, StateU8, getU8, setU8, errU } from "./runtime_base.ts"
import type { Err } from "./runtime_base.ts"
import { decodeBitmap, encodeBitmap } from "./runtime_header.ts"

export const sizeMapBody = <K, V>(values: Map<K, V>, encodeKey: (key: K) => [Uint8Array, Err], sizeValue: (value: V) => [number, Err]): [number, Err] => {
    if (!(values instanceof Map)) return [0, new Error("value is not Map")];
    if (values.size > 0xFF) return [0, new Error(`map count exceeds u8 max: ${values.size}`)];
    if (values.size === 0) return [0, undefined];
    let size = 1;
    const keys = new Set<string>();
    for (const [key, value] of values) {
        const [encoded, keyErr] = encodeKey(key);
        if (keyErr !== undefined) return [0, keyErr];
        const identity = Array.from(encoded).join(",");
        if (keys.has(identity)) return [0, new Error("duplicate encoded map key")];
        keys.add(identity);
        const [valueSize, valueErr] = sizeValue(value);
        if (valueErr !== undefined) return [0, valueErr];
        size += encoded.byteLength + valueSize;
    }
    return [size, undefined];
};

export const setMapBody = <K, V>(buf: Buffer, values: Map<K, V>, encodeKey: (key: K) => [Uint8Array, Err], setValue: (buf: Buffer, value: V) => Err): Err => {
    if (!(values instanceof Map)) return new Error("value is not Map");
    if (values.size > 0xFF) return new Error(`invalid map body count: ${values.size}`);
    if (values.size === 0) return undefined;
    const entries: { key: Uint8Array; value: V }[] = [];
    for (const [key, value] of values) {
        const [encoded, err] = encodeKey(key);
        if (err !== undefined) return err;
        entries.push({ key: encoded, value });
    }
    entries.sort((left, right) => {
        const length = Math.min(left.key.byteLength, right.key.byteLength);
        for (let i = 0; i < length; i++) if (left.key[i] !== right.key[i]) return left.key[i] - right.key[i];
        return left.key.byteLength - right.key.byteLength;
    });
    for (let i = 1; i < entries.length; i++) {
        const left = entries[i - 1].key;
        const right = entries[i].key;
        if (left.byteLength === right.byteLength && left.every((byte, index) => byte === right[index])) return new Error("duplicate encoded map key");
    }
    const start = buf.writeOffset;
    let err: Err = errU(setU8(buf, entries.length));
    if (err !== undefined) return err;
    for (let i = 0; i < entries.length; i++) {
        err = errU(buf.write(entries[i].key));
        if (err === undefined) err = setValue(buf, entries[i].value);
        if (err !== undefined && err !== null) { buf.rewindWrite(start); return new Error(`map[${i}]: ${err.message}`); }
    }
    return undefined;
};

export const getMapBody = <K, V>(buf: Buffer, count: number, getKey: (buf: Buffer) => [K, Err], getValue: (buf: Buffer) => [V, Err]): [Map<K, V>, Err] => {
    if (count <= 0 || count > 0xFF) return [new Map(), new Error(`invalid map body count: ${count}`)];
    const values = new Map<K, V>();
    for (let i = 0; i < count; i++) {
        const [key, keyErr] = getKey(buf);
        if (keyErr !== undefined) return [new Map(), new Error(`map key[${i}]: ${keyErr.message}`)];
        if (values.has(key)) return [new Map(), new Error(`duplicate map key at ${i}`)];
        const [value, valueErr] = getValue(buf);
        if (valueErr !== undefined) return [new Map(), new Error(`map value[${i}]: ${valueErr.message}`)];
        values.set(key, value);
    }
    return [values, undefined];
};

export const sizeNullableMapBody = <K, V>(values: Map<K, V | null | undefined>, encodeKey: (key: K) => [Uint8Array, Err], sizeValue: (value: V) => [number, Err]): [number, Err] => {
    if (!(values instanceof Map)) return [0, new Error("value is not Map")];
    if (values.size > 0xFF) return [0, new Error(`map count exceeds u8 max: ${values.size}`)];
    if (values.size === 0) return [0, undefined];
    let size = 1 + Math.ceil(values.size / 8);
    const keys = new Set<string>();
    for (const [key, value] of values) {
        const [encoded, keyErr] = encodeKey(key);
        if (keyErr !== undefined) return [0, keyErr];
        const identity = Array.from(encoded).join(",");
        if (keys.has(identity)) return [0, new Error("duplicate encoded map key")];
        keys.add(identity);
        size += encoded.byteLength;
        if (value !== null && value !== undefined) {
            const [itemSize, sizeErr] = sizeValue(value);
            if (sizeErr !== undefined) return [0, sizeErr];
            size += itemSize;
        }
    }
    return [size, undefined];
};

export const setNullableMapBody = <K, V>(buf: Buffer, values: Map<K, V | null | undefined>, encodeKey: (key: K) => [Uint8Array, Err], setValue: (buf: Buffer, value: V) => Err | null): Err => {
    if (!(values instanceof Map)) return new Error("value is not Map");
    if (values.size > 0xFF) return new Error(`invalid map body count: ${values.size}`);
    if (values.size === 0) return undefined;
    const entries: { key: Uint8Array; value: V | null }[] = [];
    for (const [key, value] of values) {
        const [encoded, err] = encodeKey(key);
        if (err !== undefined) return err;
        entries.push({ key: encoded, value: value ?? null });
    }
    entries.sort((a, b) => compareEncodedKeys(a.key, b.key));
    for (let i = 1; i < entries.length; i++) {
        if (compareEncodedKeys(entries[i - 1].key, entries[i].key) === 0) return new Error("duplicate encoded map key");
    }
    const start = buf.writeOffset;
    let err: Error | null = errU(setU8(buf, entries.length)) ?? null;
    if (err !== null) return err;
    const bits = entries.map(entry => entry.value === null);
    err = buf.write(encodeBitmap(bits));
    if (err !== null) {
        buf.rewindWrite(start);
        return err;
    }
    for (let i = 0; i < entries.length; i++) {
        err = errU(buf.write(entries[i].key)) ?? null;
        if (err === null && entries[i].value !== null) {
            err = setValue(buf, entries[i].value as V) ?? null;
        }
        if (err !== null) {
            buf.rewindWrite(start);
            return new Error(`map[${i}]: ${err.message}`);
        }
    }
    return undefined;
};

export const getNullableMapBody = <K, V>(buf: Buffer, count: number, getKey: (buf: Buffer) => [K, Err], getValue: (buf: Buffer) => [V, Err]): [Map<K, V | null>, Err] => {
    if (count <= 0 || count > 0xFF) return [new Map(), new Error(`invalid map body count: ${count}`)];
    const [bitmap, readErr] = buf.read(Math.ceil(count / 8));
    if (readErr !== null) return [new Map(), readErr];
    const [bits, paddingErr] = decodeBitmap(bitmap, count);
    if (paddingErr !== null) return [new Map(), paddingErr];
    const values = new Map<K, V | null>();
    for (let i = 0; i < count; i++) {
        const [key, keyErr] = getKey(buf);
        if (keyErr !== undefined) return [new Map(), keyErr];
        if (values.has(key)) return [new Map(), new Error(`duplicate map key at ${i}`)];
        if (bits[i]) {
            values.set(key, null);
            continue;
        }
        const [value, valueErr] = getValue(buf);
        if (valueErr !== undefined) return [new Map(), valueErr];
        values.set(key, value);
    }
    return [values, undefined];
};

const compareEncodedKeys = (left: Uint8Array, right: Uint8Array): number => {
    const length = Math.min(left.byteLength, right.byteLength);
    for (let i = 0; i < length; i++) if (left[i] !== right[i]) return left[i] - right[i];
    return left.byteLength - right.byteLength;
};

export const getMapCount = (buf: Buffer, state: number): [number, Err] => {
    if (state === StateZero) return [0, undefined];
    if (state !== StateU8) return [0, new Error(`invalid map state: ${state}`)];
    const [count, err] = getU8(buf);
    if (err !== null) return [0, err];
    return count === 0 ? [0, new Error("non-empty map has zero count")] : [count, undefined];
};
